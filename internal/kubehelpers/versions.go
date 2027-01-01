package kubehelpers

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Masterminds/semver"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"gopkg.in/yaml.v2"
)

type Index struct {
	APIVersion string              `yaml:"apiVersion"`
	Entries    map[string][]*Entry `yaml:"entries"`
}

type Entry struct {
	Name        string            `yaml:"name"`
	Version     string            `yaml:"version"`
	Annotations map[string]string `yaml:"annotations"`
}

// Patterns is part of versions.yaml configuration file structure
type Patterns struct {
	HelmCharts map[string]string `yaml:"helmcharts"`
	Images     map[string]string `yaml:"images"`
}

// Versions is part of versions.yaml configuration file structure
type Versions struct {
	HelmCharts map[string]string `yaml:"helmcharts"`
	Images     map[string]string `yaml:"images"`
	Patterns   Patterns          `yaml:"patterns"`
}

// registryTimeout bounds a single registry or index fetch. check-versions
// runs unattended, so a hung endpoint must not hang the cron.
const registryTimeout = 30 * time.Second

var httpClient = &http.Client{Timeout: registryTimeout}

func GetRepoIndex(url string) ([]byte, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: unexpected status %s", url, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func GetEntriesFromIndex(body []byte) (map[string][]*Entry, error) {
	var index Index
	err := yaml.Unmarshal(body, &index)
	if err != nil {
		return map[string][]*Entry{}, err
	}

	return index.Entries, nil
}

func (builder *Builder) GetHelmUpdates(debug bool, filter string) (map[string]string, error) {
	versions := builder.Versions

	// Collect the work: unique repo indexes to fetch and unique OCI charts
	// to list tags for.
	repoURLs := make(map[string]string)  // repoName -> URL
	ociCharts := make(map[string]string) // "repoURL chart" -> repoURL

	type releaseCheck struct {
		repoName string
		chart    HelmChartVersion
	}

	var checks []releaseCheck

	for _, helmRelease := range builder.HelmCharts {
		if _, ok := builder.HelmRepositories[helmRelease.RepositoryName]; !ok {
			panic("Unknown repo " + helmRelease.RepositoryName)
		}

		chartName := fmt.Sprintf("%s/%s", helmRelease.RepositoryName, helmRelease.ChartName)

		if filter != "" && !strings.Contains(chartName, filter) {
			if debug {
				log.Printf("skipping helm chart check: %s", chartName)
			}

			continue
		}

		repoURL := builder.HelmRepositories[helmRelease.RepositoryName]

		checks = append(checks, releaseCheck{repoName: helmRelease.RepositoryName, chart: helmRelease})

		if strings.HasPrefix(repoURL, "oci://") {
			ociCharts[repoURL+"/"+helmRelease.ChartName] = repoURL
		} else {
			repoURLs[helmRelease.RepositoryName] = repoURL
		}
	}

	// Fetch all repo indexes and OCI tag lists concurrently.
	var mu sync.Mutex

	repoEntries := make(map[string]map[string][]*Entry) // repoURL -> entries
	ociTags := make(map[string][]string)                // "repoURL chart" -> tags

	var wg sync.WaitGroup

	for _, repoURL := range repoURLs {
		wg.Add(1)

		go func(url string) {
			defer wg.Done()

			body, err := GetRepoIndex(url + "/index.yaml")
			if err != nil {
				panic(err)
			}

			entries, err := GetEntriesFromIndex(body)
			if err != nil {
				panic(err)
			}

			mu.Lock()
			repoEntries[url] = entries
			mu.Unlock()
		}(repoURL)
	}

	for ociChart := range ociCharts {
		wg.Add(1)

		go func(key string) {
			defer wg.Done()

			repoURL := ociCharts[key]
			chartName := strings.TrimPrefix(key, repoURL+"/")

			tags, err := OciChartTags(repoURL, chartName)
			if err != nil {
				panic(fmt.Sprintf("listing OCI chart %s: %s", key, err))
			}

			mu.Lock()
			ociTags[key] = tags
			mu.Unlock()
		}(ociChart)
	}

	wg.Wait()

	// Process each chart against the cached indexes / tag lists.
	retVersions := make(map[string]string)

	for _, check := range checks {
		chartName := fmt.Sprintf("%s/%s", check.repoName, check.chart.ChartName)

		repositoryURL := builder.HelmRepositories[check.repoName]

		var candidates []string

		if strings.HasPrefix(repositoryURL, "oci://") {
			candidates = OciPrereleaseTags(ociTags[repositoryURL+"/"+check.chart.ChartName])
		} else {
			entries := repoEntries[repositoryURL]
			if entries == nil {
				continue
			}

			// find entries for this chart
			if _, ok := entries[check.chart.ChartName]; !ok {
				panic("No chart for name " + check.chart.ChartName)
			}

			for _, chartVersion := range entries[check.chart.ChartName] {
				if chartVersion.Annotations["artifacthub.io/prerelease"] == "true" {
					continue
				}

				candidates = append(candidates, chartVersion.Version)
			}
		}

		pattern := ".+"
		if p, ok := versions.Patterns.HelmCharts[chartName]; ok {
			pattern = p
		}

		lastVersion := LatestMatchingVersion(candidates, pattern)
		if lastVersion == "" {
			continue
		}

		if lastVersion != check.chart.Version {
			retVersions[chartName] = fmt.Sprintf("%s;%s", check.chart.Version, lastVersion)
		}
	}

	return retVersions, nil
}

// LatestMatchingVersion returns the highest semver among candidates that
// match pattern, with a v prefix restored when the candidates used one.
// Returns "" when no candidate matches.
func LatestMatchingVersion(candidates []string, pattern string) string {
	foundVersions := []string{}

	for _, version := range candidates {
		matched, err := regexp.MatchString(pattern, version)
		if err != nil {
			panic(err)
		}

		if !matched {
			continue
		}

		foundVersions = append(foundVersions, version)
	}

	if len(foundVersions) == 0 {
		return ""
	}

	hasVPrefix := false

	semvers := make([]*semver.Version, len(foundVersions))
	for i, version := range foundVersions {
		if version[0] == 'v' {
			version = version[1:]
			hasVPrefix = true
		}

		v, err := semver.NewVersion(version)
		if err != nil {
			panic(fmt.Sprintf("Invalid version %s: %s", version, err))
		}

		semvers[i] = v
	}

	sort.Sort(sort.Reverse(semver.Collection(semvers)))

	if hasVPrefix {
		return "v" + semvers[0].Original()
	}

	return semvers[0].Original()
}

// OciPrereleaseTags drops tags that are semver prereleases (rc, alpha, beta,
// ...). OCI registries do not expose the artifacthub.io/prerelease annotation
// that chart indexes do, so this is how the no-prerelease rule is enforced
// for OCI repositories. Non-semver tags are dropped here too.
func OciPrereleaseTags(tags []string) []string {
	ret := []string{}

	for _, tag := range tags {
		v, err := semver.NewVersion(tag)
		if err != nil {
			continue
		}

		if v.Prerelease() != "" {
			continue
		}

		ret = append(ret, tag)
	}

	return ret
}

// OciChartTags lists the version tags of a chart in an OCI Helm repository.
// repoURL is of the form oci://registry/namespace and the chart is stored as
// the image registry/namespace/<chartName>.
func OciChartTags(repoURL, chartName string) ([]string, error) {
	ref, err := name.ParseReference(strings.TrimPrefix(repoURL, "oci://") + "/" + chartName)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), registryTimeout)
	defer cancel()

	return remote.List(ref.Context(), remote.WithContext(ctx))
}

// GetImageUpdates checks Docker images for newer versions.
// Returns a map from image name to "currentVersion;latestVersion".
func (builder *Builder) GetImageUpdates(debug bool, filter string) (map[string]string, error) {
	versions := builder.Versions

	// Deduplicate images and build the work list.
	type imageWork struct {
		name    string
		version string
		pattern string
	}

	seen := make(map[string]bool)

	var work []imageWork

	for _, image := range builder.DockerImages {
		parts := strings.Split(image, ":")

		if seen[parts[0]] {
			continue
		}

		seen[parts[0]] = true

		if filter != "" && !strings.Contains(image, filter) {
			if debug {
				log.Printf("skipping image check: %s...", image)
			}

			continue
		}

		pattern := ".+"
		if p, ok := versions.Patterns.Images[parts[0]]; ok {
			pattern = p
		}

		work = append(work, imageWork{name: parts[0], version: parts[1], pattern: pattern})
	}

	// Check all images concurrently.
	var mu sync.Mutex

	retVersions := make(map[string]string)

	var wg sync.WaitGroup

	for _, w := range work {
		wg.Add(1)

		go func(item imageWork) {
			defer wg.Done()

			if debug {
				log.Printf("checking %s...", item.name)
			}

			startTs := time.Now()

			foundVersions := GetLastImageTag(debug, item.name, item.version, item.pattern)

			if len(foundVersions) > 0 {
				mu.Lock()
				retVersions[item.name] = fmt.Sprintf("%s;%s", item.version, foundVersions[len(foundVersions)-1])
				mu.Unlock()
			}

			if debug {
				log.Printf("done checking %s after %d msec", item.name, time.Since(startTs).Milliseconds())
			}
		}(w)
	}

	wg.Wait()

	return retVersions, nil
}

// CheckVersions checks the installed releases for update
func (builder *Builder) CheckVersions(debug bool, filter string) {
	var (
		helmVersions  map[string]string
		imageVersions map[string]string
		helmErr       error
		imageErr      error
	)

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		helmVersions, helmErr = builder.GetHelmUpdates(debug, filter)
	}()

	go func() {
		defer wg.Done()
		imageVersions, imageErr = builder.GetImageUpdates(debug, filter)
	}()

	wg.Wait()

	if helmErr != nil {
		panic(helmErr)
	}

	if imageErr != nil {
		panic(imageErr)
	}

	for k, v := range helmVersions {
		fmt.Printf("%s;%s\n", k, v)
	}

	for k, v := range imageVersions {
		parts := strings.SplitN(v, ";", 2)
		fmt.Printf("%s;%s;%s\n", k, parts[0], parts[1])
	}
}

func GetLastImageTag(debug bool, image, version, pattern string) []string {
	retVersions := []string{}

	// An image pinned to :latest, or one with no version in versions.yaml,
	// has nothing to compare candidate tags against. Bail out before the
	// registry round-trip rather than listing tags we are going to discard.
	if version == "latest" || version == "" {
		return retVersions
	}

	// Same for a pinned tag that is not semver (karakeep-chrome's
	// 154.0.8037.57-r1): it cannot be ordered against candidates. Say so on
	// stderr, as stdout carries the name;old;new lines contrib/create-pr.sh
	// parses, and keep checking the other images.
	v, err := semver.NewVersion(version)
	if err != nil {
		log.Printf("skipping %s: pinned version %q is not semver, bump it by hand", image, version)

		return retVersions
	}

	imageName := image

	// Create a new registry client
	ref, err := name.ParseReference(imageName + ":latest")
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), registryTimeout)
	defer cancel()

	tags, err := remote.List(ref.Context(), remote.WithContext(ctx))
	if err != nil {
		panic(err)
	}

	for _, tag := range tags {
		matched, err := regexp.MatchString(pattern, tag)
		if err != nil {
			panic(err)
		}

		if !matched {
			if debug {
				log.Printf("tag %s was skipped as it does not match pattern %s", tag, pattern)
			}
			continue
		}

		v2, err := semver.NewVersion(tag)
		if err != nil {
			continue
		}

		if v2.GreaterThan(v) {
			// Emit the tag verbatim: the normalized semver form can point at a
			// tag that does not exist (v-prefixed-only registries, e.g.
			// ghcr.io/gethomepage/homepage), which would break the pull.
			retVersions = append(retVersions, tag)
		}
	}

	return retVersions
}

// ReadVersions reads versions.yaml, parses it and return its configuration in a Version instance
func ReadVersions(versionsFile string) (Versions, error) {
	var versions Versions

	body, err := os.ReadFile(versionsFile)
	if err != nil {
		return Versions{}, fmt.Errorf("could not open versions.yaml: %s", err.Error())
	}

	err = yaml.Unmarshal(body, &versions)
	if err != nil {
		return Versions{}, fmt.Errorf("could not unmarshal versions.yaml: %s", err.Error())
	}

	return versions, nil
}
