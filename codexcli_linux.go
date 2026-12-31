//go:build codexcli

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if err := runTerminal(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runTerminal(args []string) error {
	app := NewApp()
	if len(args) == 2 && args[0] == "--restore" {
		return restoreCodexOnly(args[1])
	}
	if len(args) != 0 {
		return errors.New("用法：不带参数配置，或 --restore 备份编号")
	}
	key, err := io.ReadAll(io.LimitReader(os.Stdin, 8193))
	if err != nil || len(key) > 8192 || len(key) == 0 {
		return errors.New("API Key 输入无效")
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return errors.New("请在交互式终端中运行")
	}
	defer tty.Close()
	return selectAndConfigure(app, strings.TrimSpace(string(key)), tty, tty)
}

func selectAndConfigure(app *App, key string, input io.Reader, out io.Writer) error {
	response, err := app.FetchModels(key)
	if err != nil {
		return fmt.Errorf("词元神模型列表检测失败（HTTP %d），请检查网络和 Key", response.Status)
	}
	ids := []string{}
	for _, m := range response.Models {
		if m.ID != "" && strings.IndexFunc(m.ID, unicode.IsControl) < 0 {
			ids = append(ids, m.ID)
			fmt.Fprintf(out, "%d. %s\n", len(ids), m.ID)
		}
	}
	if len(ids) == 0 {
		return errors.New("没有可选模型")
	}
	reader := bufio.NewScanner(input)
	fmt.Fprint(out, "请选择支持 Responses 的模型编号：")
	if !reader.Scan() {
		return errors.New("已取消")
	}
	n, err := strconv.Atoi(strings.TrimSpace(reader.Text()))
	if err != nil || n < 1 || n > len(ids) {
		return errors.New("无效的模型编号")
	}
	fmt.Fprintf(out, "将备份 ~/.codex 下的 config.toml 和 auth.json，切换到词元神 %s 并替换当前登录凭据。继续？[y/N] ", ids[n-1])
	if !reader.Scan() || !strings.EqualFold(strings.TrimSpace(reader.Text()), "y") {
		return errors.New("已取消，配置未更改")
	}
	result := app.Configure(ConfigurationRequest{Targets: []string{"codex"}, APIKey: key, Models: map[string]string{"codex": ids[n-1]}})
	if !result.Success {
		return errors.New(result.Error)
	}
	fmt.Fprintf(out, "配置完成，请重新启动 Codex。备份目录：%s\n恢复时运行本脚本并加参数 --restore %s\n", result.Backup.Path, result.Backup.ID)
	return nil
}

func restoreCodexOnly(id string) error {
	if err := checkRouterConfigurationUnlocked(); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	backups, err := listBackups()
	if err != nil {
		return err
	}
	for _, b := range backups {
		if b.ID != id || len(b.Files) != 2 || !isSafeBackupID(id) {
			continue
		}
		for i, name := range []string{"config.toml", "auth.json"} {
			f := b.Files[i]
			if f.ClientID != "codex" || f.OriginalPath != filepath.Join(home, ".codex", name) || f.BackupPath != filepath.Join(backupRoot(), id, fmt.Sprintf("%02d-%s", i, name)) {
				return errors.New("备份路径与当前 Codex 配置不匹配")
			}
			if f.Exists {
				if _, err := os.ReadFile(f.BackupPath); err != nil {
					return err
				}
			}
		}
		if err := restoreBackup(b); err != nil {
			return err
		}
		fmt.Println("已恢复 Codex 配置和登录状态，请重启 Codex。")
		return nil
	}
	return errors.New("找不到对应的 Codex 独立备份")
}
