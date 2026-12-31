package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	updateDownloadBaseURL = "https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant"
	updateManifestURL     = updateDownloadBaseURL + "/update.json"
	githubReleaseAPIURL   = "https://api.github.com/repos/China-520-1314/ciyuanshen-config-assistant/releases/latest"
	defaultGatewayURL     = "https://api.ciyuanshen.top/v1"
	claudeGatewayURL      = "https://api.ciyuanshen.top"
	geminiGatewayURL      = "https://api.ciyuanshen.top"
	geminiAPIVersion      = "v1"
	managedProviderName   = "ciyuanshen"
	// Update installers can be several megabytes and GitHub may take longer
	// than routine API calls to begin or finish a download.
	updateDownloadTimeout  = 10 * time.Minute
	maxUpdateInstallerSize = 300 * 1024 * 1024
	updateProgressEvent    = "ciyuanshen:update-progress"
)

// appVersion is a variable so release builds can inject their tag with
// -ldflags "-X main.appVersion=..." while local builds keep a useful default.
var appVersion = "0.2.71"

type InstallUpdateResult struct {
	Success     bool   `json:"success"`
	Message     string `json:"message,omitempty"`
	Error       string `json:"error,omitempty"`
	DownloadURL string `json:"downloadUrl,omitempty"`
}

// UpdateProgress is emitted while an installer is being downloaded, verified,
// and handed off to NSIS. TotalBytes is zero when the download server does not
// provide a content length.
type UpdateProgress struct {
	Stage           string `json:"stage"`
	Message         string `json:"message"`
	DownloadedBytes int64  `json:"downloadedBytes,omitempty"`
	TotalBytes      int64  `json:"totalBytes,omitempty"`
	Percent         int    `json:"percent,omitempty"`
}

// App is the bridge exposed to the Wails frontend. It never persists the API
// key in the assistant's own data directory; the key only lives in memory for
// the duration of a scan or configuration transaction.
type App struct {
	ctx         context.Context
	client      *http.Client
	operation   sync.Mutex
	lifecycleMu sync.Mutex
	accountMu   sync.RWMutex
	account     dashboardSession
	// accountRenewMu makes an expired-session recovery a single login attempt
	// even when the frontend starts several account requests at once.
	accountRenewMu           sync.Mutex
	accountAutoRenewDisabled bool
	provisionMu              sync.Mutex
	provisions               map[string]provisionedToolKey
	restartTool              toolRestartFunc
	routerMu                 sync.Mutex
	routers                  map[string]*modelRouter
	skinMu                   sync.Mutex
	antigravityAppMu         sync.Mutex
	antigravityAppServer     *http.Server
	antigravityAppKey        string
	antigravityAppToken      string
	antigravityAppModel      string
	antigravityAppModels     []string
}

type toolRestartFunc func(string) ToolRestartResult

type AppInfo struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	Platform          string `json:"platform"`
	UpdateManifestURL string `json:"updateManifestUrl"`
	GatewayURL        string `json:"gatewayUrl"`
}

type ClientStatus struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Supported      bool   `json:"supported"`
	Installed      bool   `json:"installed"`
	ExecutablePath string `json:"executablePath"`
	ConfigPath     string `json:"configPath"`
	ConfigExists   bool   `json:"configExists"`
	ConfigState    string `json:"configState"`
	Version        string `json:"version"`
	Detail         string `json:"detail"`
}

type EnvironmentReport struct {
	OS        string         `json:"os"`
	Home      string         `json:"home"`
	ScannedAt time.Time      `json:"scannedAt"`
	Clients   []ClientStatus `json:"clients"`
}

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object,omitempty"`
	OwnedBy string `json:"owned_by,omitempty"`
}

type ModelResponse struct {
	Models   []Model `json:"models"`
	Status   int     `json:"status"`
	Message  string  `json:"message,omitempty"`
	Endpoint string  `json:"endpoint"`
}

type ConfigurationRequest struct {
	APIKey                    string                     `json:"apiKey"`
	Targets                   []string                   `json:"targets"`
	Models                    map[string]string          `json:"models"`
	ModelLists                map[string][]string        `json:"modelLists,omitempty"`
	ClaudeDesktopModels       []string                   `json:"claudeDesktopModels,omitempty"`
	CodexExperimentalSettings *CodexExperimentalSettings `json:"codexExperimentalSettings,omitempty"`
}

// CodexExperimentalSettings includes opt-in service tiers. Retired fields
// remain for compatibility with old bridge requests and are never written.
type CodexExperimentalSettings struct {
	useLinuxGateway                     bool
	ServiceTier                         string `json:"serviceTier"`
	FastMode                            bool   `json:"fastMode"`
	ContextManagementExperimentalMode   bool   `json:"contextManagementExperimentalMode"`
	TokenBudgetEnabled                  bool   `json:"tokenBudgetEnabled"`
	TokenBudgetUseHistoryNotesExtension bool   `json:"tokenBudgetUseHistoryNotesExtension"`
}

type FilePreview struct {
	ClientID string `json:"clientId"`
	Path     string `json:"path"`
	Action   string `json:"action"`
}

type ConfigurationPreview struct {
	Files    []FilePreview `json:"files"`
	Warnings []string      `json:"warnings"`
	Error    string        `json:"error,omitempty"`
}

type ConfigureResult struct {
	Success    bool                `json:"success"`
	Backup     *BackupInfo         `json:"backup,omitempty"`
	Files      []FilePreview       `json:"files"`
	Warnings   []string            `json:"warnings"`
	Error      string              `json:"error,omitempty"`
	Configured []string            `json:"configured"`
	Restarts   []ToolRestartResult `json:"restarts,omitempty"`
	FinishedAt time.Time           `json:"finishedAt"`
}

// NewApp creates the application service.
func NewApp() *App {
	return &App{
		client:      &http.Client{Timeout: 15 * time.Second},
		provisions:  map[string]provisionedToolKey{},
		restartTool: restartConfiguredTool,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	_, _ = a.StopModelRouter()
	a.stopAntigravityAppProxy(ctx)
}

func (a *App) GetAppInfo() AppInfo {
	return AppInfo{
		Name:              "词元神一键配置助手",
		Version:           appVersion,
		Platform:          runtime.GOOS,
		UpdateManifestURL: updateManifestURL,
		GatewayURL:        defaultGatewayURL,
	}
}

func (a *App) ScanEnvironment() EnvironmentReport {
	return scanEnvironment()
}

func (a *App) FetchModels(apiKey string) (ModelResponse, error) {
	return a.fetchGatewayModels(apiKey)
}

func (a *App) PreviewConfiguration(request ConfigurationRequest) ConfigurationPreview {
	operations, warnings, err := buildConfiguration(request)
	preview := ConfigurationPreview{Warnings: warnings}
	if err != nil {
		preview.Error = err.Error()
		return preview
	}
	for _, operation := range operations {
		preview.Files = append(preview.Files, FilePreview{
			ClientID: operation.ClientID,
			Path:     operation.Path,
			Action:   operation.Action,
		})
	}
	return preview
}

func (a *App) Configure(request ConfigurationRequest) ConfigureResult {
	a.operation.Lock()
	defer a.operation.Unlock()

	result := ConfigureResult{FinishedAt: time.Now()}
	if err := checkRouterConfigurationUnlocked(); err != nil {
		result.Error = err.Error()
		return result
	}
	operations, warnings, err := buildConfiguration(request)
	result.Warnings = warnings
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Files = make([]FilePreview, 0, len(operations))
	for _, operation := range operations {
		result.Files = append(result.Files, FilePreview{
			ClientID: operation.ClientID,
			Path:     operation.Path,
			Action:   operation.Action,
		})
	}

	backup, err := createBackup(operations)
	if err != nil {
		result.Error = "创建配置备份失败：" + err.Error()
		return result
	}
	result.Backup = &backup

	for _, operation := range operations {
		if err := atomicWrite(operation.Path, operation.Content); err != nil {
			if restoreErr := restoreBackup(backup); restoreErr != nil {
				result.Error = fmt.Sprintf("写入 %s 失败，回滚也失败：%v；备份仍保留在 %s", operation.Path, err, backup.Path)
			} else {
				result.Error = fmt.Sprintf("写入 %s 失败，已自动回滚：%v", operation.Path, err)
			}
			return result
		}
	}

	for _, operation := range operations {
		if err := validateWrittenConfig(operation); err != nil {
			_ = restoreBackup(backup)
			result.Error = fmt.Sprintf("写入后校验失败，已回滚：%v", err)
			return result
		}
	}
	result.Success = true
	seenTargets := make(map[string]bool, len(request.Targets))
	for _, target := range request.Targets {
		normalized := strings.ToLower(strings.TrimSpace(target))
		if normalized == "" || seenTargets[normalized] {
			continue
		}
		seenTargets[normalized] = true
		result.Configured = append(result.Configured, normalized)
	}
	result.Restarts = a.restartConfiguredTools(result.Configured)
	return result
}

func (a *App) ListBackups() ([]BackupInfo, error) {
	return listBackups()
}

func (a *App) GetBackupRoot() string {
	return backupRoot()
}

func (a *App) RestoreBackup(id string) error {
	a.operation.Lock()
	defer a.operation.Unlock()
	if err := checkRouterConfigurationUnlocked(); err != nil {
		return err
	}
	return restoreBackupByID(id)
}

func (a *App) DeleteBackup(id string) error {
	a.operation.Lock()
	defer a.operation.Unlock()
	return deleteBackupByID(id)
}

func (a *App) CheckForUpdates() UpdateInfo {
	manifestUpdate := checkForUpdates(a.client, appVersion, updateManifestURL)
	if manifestUpdate.Error == "" {
		return manifestUpdate
	}
	githubUpdate := checkGitHubRelease(a.client, appVersion, githubReleaseAPIURL)
	return preferUpdateSource(manifestUpdate, githubUpdate)
}

// preferUpdateSource keeps mainland users on the self-hosted release mirror
// whenever it is healthy. GitHub remains the fallback for mirror outages.
func preferUpdateSource(primary, fallback UpdateInfo) UpdateInfo {
	if primary.Error == "" {
		return primary
	}
	if fallback.Error == "" {
		return fallback
	}
	primary.Error = primary.Error + "；" + fallback.Error
	return primary
}

// InstallLatestUpdate downloads and verifies the latest Windows installer,
// then hands off to a detached PowerShell process so the current executable
// can exit before NSIS replaces it. A self-hosted Chinese-optimized source is
// tried first; a matching GitHub release asset is used automatically if that
// source cannot provide a verified installer. macOS publishes a DMG/ZIP for
// manual installation because replacing a running signed app bundle is not
// handled by this Windows-specific handoff.
func (a *App) InstallLatestUpdate() (result InstallUpdateResult) {
	defer func() {
		if !result.Success && result.Error != "" {
			a.emitUpdateProgress(UpdateProgress{Stage: "failed", Message: result.Error})
		}
	}()
	a.emitUpdateProgress(UpdateProgress{Stage: "checking", Message: "正在检查可用更新"})
	if runtime.GOOS != "windows" {
		result.Error = "当前平台请在版本更新页下载官方安装包后手动安装"
		return result
	}
	update := a.CheckForUpdates()
	if update.Error != "" {
		result.Error = update.Error
		return result
	}
	if !update.UpdateAvailable {
		result.Error = "当前已经是最新版本"
		return result
	}
	downloaded, err := a.downloadLatestInstaller(update)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	tempPath := downloaded.path
	currentExecutable, executableErr := os.Executable()
	if executableErr != nil {
		_ = os.Remove(tempPath)
		result.Error = "无法确定当前程序路径：" + executableErr.Error()
		return result
	}
	processName := strings.TrimSuffix(filepath.Base(currentExecutable), filepath.Ext(currentExecutable))
	installScript := buildUpdateInstallScript(os.Getpid(), processName, currentExecutable, tempPath)
	command := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", installScript)
	command.Stdin = nil
	a.emitUpdateProgress(UpdateProgress{Stage: "installing", Message: "正在启动安装程序", DownloadedBytes: downloaded.downloadedBytes, TotalBytes: downloaded.totalBytes, Percent: 100})
	if err := command.Start(); err != nil {
		_ = os.Remove(tempPath)
		result.Error = "启动更新安装程序失败：" + err.Error()
		return result
	}
	result.Success = true
	result.DownloadURL = downloaded.downloadURL
	result.Message = "更新包已下载，应用将关闭并自动安装最新版"
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
	return result
}

type downloadedUpdate struct {
	path            string
	downloadURL     string
	downloadedBytes int64
	totalBytes      int64
}

func (a *App) downloadLatestInstaller(update UpdateInfo) (downloadedUpdate, error) {
	return downloadUpdateWithFallback(a.client, update, a.githubFallbackForUpdate, a.emitUpdateProgress)
}

// githubFallbackForUpdate only accepts the exact release version selected by
// the mirror. The mirror SHA256 remains authoritative when GitHub does not
// expose an asset digest, so a fallback cannot bypass integrity verification.
func (a *App) githubFallbackForUpdate(primary UpdateInfo) (UpdateInfo, error) {
	fallback := checkGitHubRelease(a.client, appVersion, githubReleaseAPIURL)
	if fallback.Error != "" {
		return UpdateInfo{}, errors.New(fallback.Error)
	}
	if !fallback.UpdateAvailable || compareVersions(fallback.LatestVersion, primary.LatestVersion) != 0 {
		return UpdateInfo{}, fmt.Errorf("GitHub 最新版本与更新源不一致（更新源 v%s，GitHub v%s）", primary.LatestVersion, fallback.LatestVersion)
	}
	primarySHA := normaliseSHA256(primary.SHA256)
	fallbackSHA := normaliseSHA256(fallback.SHA256)
	if primarySHA != "" && fallbackSHA != "" && !strings.EqualFold(primarySHA, fallbackSHA) {
		return UpdateInfo{}, errors.New("GitHub 安装包校验值与中国优化更新源不一致")
	}
	if primarySHA != "" {
		fallback.SHA256 = primarySHA
	}
	if normaliseSHA256(fallback.SHA256) == "" {
		return UpdateInfo{}, errors.New("GitHub 安装包缺少有效 SHA256，已取消备用下载")
	}
	return fallback, nil
}

// downloadUpdateWithFallback downloads from the self-hosted source first. A
// failure while connecting, reading, saving, or verifying that installer
// automatically retries the matching GitHub release asset.
func downloadUpdateWithFallback(client *http.Client, primary UpdateInfo, fallback func(UpdateInfo) (UpdateInfo, error), report func(UpdateProgress)) (downloadedUpdate, error) {
	if err := validateUpdateDownloadURL(primary.DownloadURL); err != nil {
		return downloadedUpdate{}, err
	}
	primaryDownload, primaryErr := downloadAndVerifyUpdate(client, primary, "中国优化线路", report)
	if primaryErr == nil {
		return primaryDownload, nil
	}
	if !isSelfHostedUpdateURL(primary.DownloadURL) || fallback == nil {
		return downloadedUpdate{}, primaryErr
	}
	if report != nil {
		report(UpdateProgress{Stage: "fallback", Message: "中国优化线路下载失败，正在改用 GitHub 备用源"})
	}
	fallbackUpdate, fallbackLookupErr := fallback(primary)
	if fallbackLookupErr != nil {
		return downloadedUpdate{}, fmt.Errorf("中国优化线路下载失败：%v；GitHub 备用下载不可用：%w", primaryErr, fallbackLookupErr)
	}
	if err := validateUpdateDownloadURL(fallbackUpdate.DownloadURL); err != nil {
		return downloadedUpdate{}, fmt.Errorf("中国优化线路下载失败：%v；GitHub 备用下载地址无效：%w", primaryErr, err)
	}
	fallbackDownload, fallbackErr := downloadAndVerifyUpdate(client, fallbackUpdate, "GitHub 备用源", report)
	if fallbackErr != nil {
		return downloadedUpdate{}, fmt.Errorf("中国优化线路下载失败：%v；GitHub 备用下载失败：%w", primaryErr, fallbackErr)
	}
	return fallbackDownload, nil
}

func downloadAndVerifyUpdate(baseClient *http.Client, update UpdateInfo, source string, report func(UpdateProgress)) (downloadedUpdate, error) {
	expected := normaliseSHA256(update.SHA256)
	if expected == "" {
		return downloadedUpdate{}, errors.New("更新清单缺少有效 SHA256，已取消安装")
	}
	tempFile, err := os.CreateTemp("", "ciyuanshen-config-assistant-update-*.exe")
	if err != nil {
		return downloadedUpdate{}, fmt.Errorf("创建更新临时文件失败：%w", err)
	}
	tempPath := tempFile.Name()
	completed := false
	defer func() {
		_ = tempFile.Close()
		if !completed {
			_ = os.Remove(tempPath)
		}
	}()

	request, err := http.NewRequest(http.MethodGet, update.DownloadURL, nil)
	if err != nil {
		return downloadedUpdate{}, errors.New("更新下载地址无效")
	}
	request.Header.Set("User-Agent", "CiyuanShen-Config-Assistant/"+appVersion)
	response, err := newUpdateDownloadHTTPClient(baseClient).Do(request)
	if err != nil {
		return downloadedUpdate{}, fmt.Errorf("下载更新失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return downloadedUpdate{}, fmt.Errorf("更新下载服务返回 HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxUpdateInstallerSize {
		return downloadedUpdate{}, errors.New("更新包超过允许大小，已取消下载")
	}
	totalBytes := response.ContentLength
	if totalBytes < 0 {
		totalBytes = 0
	}
	message := "正在下载更新包"
	if source != "" {
		message = "正在通过" + source + "下载更新包"
	}
	if report != nil {
		report(UpdateProgress{Stage: "downloading", Message: message, TotalBytes: totalBytes})
	}
	progressWriter := newUpdateProgressWriterWithMessage(tempFile, totalBytes, message, report)
	limited := io.LimitReader(response.Body, maxUpdateInstallerSize+1)
	if _, err := io.Copy(progressWriter, limited); err != nil {
		return downloadedUpdate{}, fmt.Errorf("保存更新包失败：%w", err)
	}
	if progressWriter.downloaded > maxUpdateInstallerSize {
		return downloadedUpdate{}, errors.New("更新包超过允许大小，已取消下载")
	}
	progressWriter.emit(true)
	if err := tempFile.Close(); err != nil {
		return downloadedUpdate{}, fmt.Errorf("关闭更新文件失败：%w", err)
	}
	if report != nil {
		report(UpdateProgress{Stage: "verifying", Message: "正在校验更新包", DownloadedBytes: progressWriter.downloaded, TotalBytes: totalBytes, Percent: 100})
	}
	actual, hashErr := fileSHA256(tempPath)
	if hashErr != nil {
		return downloadedUpdate{}, fmt.Errorf("校验更新包失败：%w", hashErr)
	}
	if !strings.EqualFold(actual, expected) {
		return downloadedUpdate{}, errors.New("更新包校验失败，已取消安装")
	}
	completed = true
	return downloadedUpdate{path: tempPath, downloadURL: update.DownloadURL, downloadedBytes: progressWriter.downloaded, totalBytes: totalBytes}, nil
}

func isSelfHostedUpdateURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "api.ciyuanshen.top" || host == "ciyuanshen.top"
}

func (a *App) emitUpdateProgress(progress UpdateProgress) {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, updateProgressEvent, progress)
	}
}

type updateProgressWriter struct {
	writer      io.Writer
	total       int64
	message     string
	downloaded  int64
	lastBytes   int64
	lastPercent int
	report      func(UpdateProgress)
}

func newUpdateProgressWriter(writer io.Writer, total int64, report func(UpdateProgress)) *updateProgressWriter {
	return newUpdateProgressWriterWithMessage(writer, total, "正在下载更新包", report)
}

func newUpdateProgressWriterWithMessage(writer io.Writer, total int64, message string, report func(UpdateProgress)) *updateProgressWriter {
	return &updateProgressWriter{writer: writer, total: total, message: message, lastPercent: -1, report: report}
}

func (writer *updateProgressWriter) Write(data []byte) (int, error) {
	written, err := writer.writer.Write(data)
	if written > 0 {
		writer.downloaded += int64(written)
		writer.emit(false)
	}
	return written, err
}

func (writer *updateProgressWriter) emit(force bool) {
	if writer.report == nil {
		return
	}
	percent := 0
	if writer.total > 0 {
		percent = int(writer.downloaded * 100 / writer.total)
		if percent > 100 {
			percent = 100
		}
		if !force && percent == writer.lastPercent {
			return
		}
	} else if !force && writer.downloaded-writer.lastBytes < 512*1024 {
		return
	}
	writer.lastPercent = percent
	writer.lastBytes = writer.downloaded
	writer.report(UpdateProgress{
		Stage:           "downloading",
		Message:         writer.message,
		DownloadedBytes: writer.downloaded,
		TotalBytes:      writer.total,
		Percent:         percent,
	})
}

// newUpdateDownloadHTTPClient keeps the normal client transport settings while
// isolating the installer download from the short timeout used by API calls.
func newUpdateDownloadHTTPClient(base *http.Client) *http.Client {
	client := &http.Client{Timeout: updateDownloadTimeout}
	if base == nil {
		return client
	}
	client.Transport = base.Transport
	client.CheckRedirect = base.CheckRedirect
	client.Jar = base.Jar
	return client
}

func validateUpdateDownloadURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || strings.ToLower(parsed.Scheme) != "https" {
		return errors.New("更新下载地址不是 HTTPS")
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "github.com" && host != "objects.githubusercontent.com" && host != "api.ciyuanshen.top" && host != "ciyuanshen.top" {
		return errors.New("更新下载地址不是受信任的官方地址")
	}
	return nil
}

func normaliseSHA256(value string) string {
	value = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(value), "sha256:"))
	if len(value) != sha256.Size*2 {
		return ""
	}
	if _, err := hex.DecodeString(value); err != nil {
		return ""
	}
	return value
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func powershellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func buildUpdateInstallScript(oldPID int, processName, currentExecutable, installerPath string) string {
	// The app can have more than one process with the same image (for example
	// after a second launch). Waiting on only the initiating PID leaves another
	// process holding the installed executable and makes NSIS show a file-lock
	// retry dialog. Stop every instance of this image, then wait for handles to
	// drain before starting the installer.
	return fmt.Sprintf(`$ErrorActionPreference='Stop'; $oldPid=%d; $processName=%s; $currentExecutable=%s; $installer=%s; $installDirectory=Split-Path -Parent $currentExecutable; $log=Join-Path $env:TEMP 'ciyuanshen-update-install.log'; try { Start-Sleep -Milliseconds 700; Stop-Process -Id $oldPid -Force -ErrorAction SilentlyContinue; Get-Process -Name $processName -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue; for ($attempt=0; $attempt -lt 50; $attempt++) { if (-not (Get-Process -Name $processName -ErrorAction SilentlyContinue)) { break }; Start-Sleep -Milliseconds 200 }; Start-Sleep -Milliseconds 500; $installed=Start-Process -FilePath $installer -ArgumentList ('/S /D=' + $installDirectory) -Wait -PassThru; if ($installed.ExitCode -ne 0) { throw ('Installer exit code: ' + $installed.ExitCode) }; if (-not (Test-Path -LiteralPath $currentExecutable)) { throw 'Installed executable not found' }; Start-Process -FilePath $currentExecutable; Remove-Item -LiteralPath $installer -Force -ErrorAction SilentlyContinue } catch { $_ | Out-String | Set-Content -LiteralPath $log -Encoding UTF8; Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show(('Update installation failed. Installer: ' + $installer + [Environment]::NewLine + 'Log: ' + $log), 'CiyuanShen Update') | Out-Null; exit 1 }`, oldPID, powershellQuote(processName), powershellQuote(currentExecutable), powershellQuote(installerPath))
}

func (a *App) OpenExternalURL(url string) error {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(url)), "https://") {
		return errors.New("只允许打开 HTTPS 地址")
	}
	if a.ctx == nil {
		return errors.New("应用尚未初始化")
	}
	wailsRuntime.BrowserOpenURL(a.ctx, strings.TrimSpace(url))
	return nil
}
