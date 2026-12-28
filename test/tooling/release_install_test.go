package tooling

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// releaseWorkflowRelativePath is the workflow that builds and publishes releases.
const releaseWorkflowRelativePath = ".github/workflows/release.yml"

// releaseBuildJobName is the job in release.yml whose matrix lists the targets.
const releaseBuildJobName = "build"

// releasePackageStepName is the build step that writes the release archives.
const releasePackageStepName = "Package"

// matrixGoosTemplate and matrixGoarchTemplate are the GitHub Actions
// expressions the Package step uses for the matrix values.
const (
	matrixGoosTemplate   = "${{ matrix.goos }}"
	matrixGoarchTemplate = "${{ matrix.goarch }}"
)

// checksumFileSuffix ends the name of the checksum file published next to an archive.
const checksumFileSuffix = ".sha256"

// readmeInstallHeading and readmePrerequisitesHeading are the README
// subsections holding the install example and the host requirements.
const (
	readmeInstallHeading       = "### Pre-built binaries"
	readmePrerequisitesHeading = "### Prerequisites"
)

// latestDownloadPattern captures the file name of every GitHub
// releases/latest/download link.
var latestDownloadPattern = regexp.MustCompile(`releases/latest/download/([^\s)"'` + "`" + `]+)`)

// checksumDownloadPattern matches a curl command that downloads a .sha256 file.
var checksumDownloadPattern = regexp.MustCompile(`curl\s[^\n]*\.sha256(\s|$)`)

// releaseTarget is one goos/goarch entry of the build matrix.
type releaseTarget struct {
	Goos   string `yaml:"goos"`   // target operating system, e.g. linux
	Goarch string `yaml:"goarch"` // target architecture, e.g. amd64
}

// releaseStep is the part of a workflow step the tests read.
type releaseStep struct {
	Name string `yaml:"name"` // step name shown in the Actions log
	Run  string `yaml:"run"`  // shell script the step runs
}

// releaseMatrix holds the build matrix's include list.
type releaseMatrix struct {
	Include []releaseTarget `yaml:"include"` // one entry per built target
}

// releaseStrategy holds a job's strategy block.
type releaseStrategy struct {
	Matrix releaseMatrix `yaml:"matrix"` // the targets the job runs for
}

// releaseJob is the part of a workflow job the tests read.
type releaseJob struct {
	Strategy releaseStrategy `yaml:"strategy"` // build matrix
	Steps    []releaseStep   `yaml:"steps"`    // steps in run order
}

// releaseWorkflow is the part of release.yml the tests read.
type releaseWorkflow struct {
	Jobs map[string]releaseJob `yaml:"jobs"` // jobs by their key
}

// versionFreeArchiveName is the archive name a releases/latest/download link
// can rely on for one target, e.g. vmherd-linux-amd64.tar.gz.
func versionFreeArchiveName(buildTarget releaseTarget) string {
	return "vmherd-" + buildTarget.Goos + "-" + buildTarget.Goarch + ".tar.gz"
}

// readReleaseBuild parses release.yml and returns the build matrix's targets
// and the Package step's script.
func readReleaseBuild(t *testing.T) ([]releaseTarget, string) {
	t.Helper()
	var workflow releaseWorkflow
	if err := yaml.Unmarshal([]byte(readRepositoryFile(t, releaseWorkflowRelativePath)), &workflow); err != nil {
		t.Fatalf("parsing %s: %v", releaseWorkflowRelativePath, err)
	}
	buildJob, jobFound := workflow.Jobs[releaseBuildJobName]
	if !jobFound || len(buildJob.Strategy.Matrix.Include) == 0 {
		t.Fatalf("%s has no job %q with a strategy.matrix.include list", releaseWorkflowRelativePath, releaseBuildJobName)
	}
	for _, buildStep := range buildJob.Steps {
		if buildStep.Name == releasePackageStepName {
			return buildJob.Strategy.Matrix.Include, buildStep.Run
		}
	}
	t.Fatalf("%s job %q has no step named %q", releaseWorkflowRelativePath, releaseBuildJobName, releasePackageStepName)
	return nil, ""
}

// packageScriptWrites reports whether the Package step, with the matrix
// templates filled in for one target, writes the version-free archive and
// runs sha256sum over that name into its .sha256 file.
func packageScriptWrites(packageScript string, buildTarget releaseTarget) (archiveWritten, checksumWritten bool) {
	archiveName := versionFreeArchiveName(buildTarget)
	targetScript := strings.NewReplacer(matrixGoosTemplate, buildTarget.Goos, matrixGoarchTemplate, buildTarget.Goarch).Replace(packageScript)
	for _, scriptLine := range strings.Split(targetScript, "\n") {
		lineFields := unquotedFields(scriptLine)
		if isChecksumCommandFor(lineFields, archiveName) {
			checksumWritten = true
		} else if len(lineFields) > 0 && lineFields[0] != "sha256sum" && containsField(lineFields, archiveName) {
			archiveWritten = true
		}
	}
	return archiveWritten, checksumWritten
}

// publishedVersionFreeNames returns the sorted version-free archive and
// checksum names the Package step writes for the build matrix.
func publishedVersionFreeNames(buildTargets []releaseTarget, packageScript string) []string {
	publishedNames := []string{}
	for _, buildTarget := range buildTargets {
		archiveWritten, checksumWritten := packageScriptWrites(packageScript, buildTarget)
		archiveName := versionFreeArchiveName(buildTarget)
		if archiveWritten {
			publishedNames = append(publishedNames, archiveName)
		}
		if checksumWritten {
			publishedNames = append(publishedNames, archiveName+checksumFileSuffix)
		}
	}
	sort.Strings(publishedNames)
	return publishedNames
}

// unquotedFields splits a shell line into words and strips surrounding quotes.
func unquotedFields(scriptLine string) []string {
	var lineFields []string
	for _, lineField := range strings.Fields(scriptLine) {
		lineFields = append(lineFields, strings.Trim(lineField, `"'`))
	}
	return lineFields
}

// isChecksumCommandFor reports whether a script line is
// `sha256sum <archive> > <archive>.sha256`.
func isChecksumCommandFor(lineFields []string, archiveName string) bool {
	return len(lineFields) == 4 && lineFields[0] == "sha256sum" && lineFields[1] == archiveName &&
		lineFields[2] == ">" && lineFields[3] == archiveName+checksumFileSuffix
}

// TestReleaseWorkflowPublishesVersionFreeAssets checks that the Package step
// writes vmherd-<goos>-<goarch>.tar.gz for every matrix target and a .sha256
// computed over that same name, so releases/latest/download links work.
func TestReleaseWorkflowPublishesVersionFreeAssets(t *testing.T) {
	buildTargets, packageScript := readReleaseBuild(t)
	for _, buildTarget := range buildTargets {
		archiveName := versionFreeArchiveName(buildTarget)
		archiveWritten, checksumWritten := packageScriptWrites(packageScript, buildTarget)
		if !archiveWritten {
			t.Errorf("%s step %q never writes %s for %s/%s", releaseWorkflowRelativePath, releasePackageStepName, archiveName, buildTarget.Goos, buildTarget.Goarch)
		}
		if !checksumWritten {
			t.Errorf("%s step %q has no line `sha256sum %s > %s%s`", releaseWorkflowRelativePath, releasePackageStepName, archiveName, archiveName, checksumFileSuffix)
		}
	}
}

// containsField reports whether one of the line's words equals wantedField.
func containsField(lineFields []string, wantedField string) bool {
	for _, lineField := range lineFields {
		if lineField == wantedField {
			return true
		}
	}
	return false
}

// TestReadmeDownloadURLsMatchReleaseAssets checks that every
// releases/latest/download file in the README is one release.yml publishes.
func TestReadmeDownloadURLsMatchReleaseAssets(t *testing.T) {
	publishedNames := publishedVersionFreeNames(readReleaseBuild(t))
	readmeLinks := latestDownloadPattern.FindAllStringSubmatch(readRepositoryFile(t, readmeRelativePath), -1)
	if len(readmeLinks) == 0 {
		t.Fatalf("%s has no releases/latest/download link: the install section lost its download links", readmeRelativePath)
	}
	for _, readmeLink := range readmeLinks {
		if !containsField(publishedNames, readmeLink[1]) {
			t.Errorf("%s links %s, but %s publishes no such file (version-free names it publishes: %v)",
				readmeRelativePath, readmeLink[0], releaseWorkflowRelativePath, publishedNames)
		}
	}
}

// firstCodeBlock returns the content of the first ``` fenced block in a text,
// without the fence line and its language tag.
func firstCodeBlock(sectionText string) string {
	const codeFence = "```"
	blockStart := strings.Index(sectionText, codeFence)
	if blockStart == -1 {
		return ""
	}
	blockText := sectionText[blockStart:]
	if fenceLineEnd := strings.Index(blockText, "\n"); fenceLineEnd != -1 {
		blockText = blockText[fenceLineEnd+1:]
	}
	if blockEnd := strings.Index(blockText, codeFence); blockEnd != -1 {
		blockText = blockText[:blockEnd]
	}
	return blockText
}

// readmeSubsection returns the README text from a "### " heading to the next
// "### " or "## " heading.
func readmeSubsection(readmeContent, heading string) string {
	sectionText := readmeSection(readmeContent, heading)
	if nextHeading := strings.Index(sectionText, "\n### "); nextHeading != -1 {
		sectionText = sectionText[:nextHeading]
	}
	return sectionText
}

// TestReadmeInstallVerifiesChecksum checks that the README's install example
// downloads the .sha256, runs sha256sum -c, and unpacks with tar only after
// the check passed (chained with &&).
func TestReadmeInstallVerifiesChecksum(t *testing.T) {
	installBlock := firstCodeBlock(readmeSubsection(readRepositoryFile(t, readmeRelativePath), readmeInstallHeading))
	if installBlock == "" {
		t.Fatalf("%s section %q has no code block", readmeRelativePath, readmeInstallHeading)
	}
	checksumDownload := checksumDownloadPattern.FindStringIndex(installBlock)
	checkPosition := strings.Index(installBlock, "sha256sum -c")
	unpackPosition := strings.Index(installBlock, "tar x")
	if checksumDownload == nil {
		t.Errorf("%s install example downloads no %s file:\n%s", readmeRelativePath, checksumFileSuffix, installBlock)
	}
	if checkPosition == -1 {
		t.Fatalf("%s install example never runs `sha256sum -c`:\n%s", readmeRelativePath, installBlock)
	}
	if checksumDownload != nil && checksumDownload[0] > checkPosition {
		t.Errorf("%s install example runs `sha256sum -c` before downloading the %s file", readmeRelativePath, checksumFileSuffix)
	}
	if unpackPosition == -1 || unpackPosition < checkPosition {
		t.Fatalf("%s install example must unpack with `tar x` after `sha256sum -c`:\n%s", readmeRelativePath, installBlock)
	}
	if !strings.Contains(installBlock[checkPosition:unpackPosition], "&&") {
		t.Errorf("%s install example must chain `sha256sum -c` and `tar` with && so a failed check stops it", readmeRelativePath)
	}
}

// TestReadmeExplainsSudoUse checks that the README's prerequisites say which
// commands use sudo and that running without a terminal needs passwordless sudo.
func TestReadmeExplainsSudoUse(t *testing.T) {
	prerequisitesText := strings.ToLower(readmeSection(readRepositoryFile(t, readmeRelativePath), readmePrerequisitesHeading))
	if prerequisitesText == "" {
		t.Fatalf("%s has no section %q", readmeRelativePath, readmePrerequisitesHeading)
	}
	for _, requiredWord := range []string{"virsh", "passwordless", "terminal"} {
		if !strings.Contains(prerequisitesText, requiredWord) {
			t.Errorf("%s section %q never says %q: it must explain what vmherd runs through sudo and that runs without a terminal need passwordless sudo",
				readmeRelativePath, readmePrerequisitesHeading, requiredWord)
		}
	}
}
