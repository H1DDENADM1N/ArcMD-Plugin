package main

import (
	"fmt"
	"strconv"
	"strings"

	"arcmdplugin/plugins/blind_watermark/wm"
	"arcmdplugin/sdk"
)

type command string

const (
	cmdAdd    command = "add"
	cmdParse  command = "parse"
	cmdUpdate command = "update"
	cmdDelete command = "delete"
)

// deps is the seam that lets the shell run natively in tests: sdk host calls
// only work inside a wasm plugin, while run itself is ordinary Go.
type deps struct {
	config func() (map[string]any, error)
	secret func(key string) (string, error)
	read   func(spaceID, path string) ([]byte, sdk.SpaceFileMeta, error)
	write  func(spaceID, path string, data []byte, sha string, modTime int64) (sdk.SpaceFileMeta, error)
}

func realDeps() deps {
	return deps{
		config: sdk.Config,
		secret: secret,
		read:   sdk.SpaceRead,
		write:  sdk.SpaceWrite,
	}
}

// secret reads a "secret" setting. ConfigStore deliberately excludes those
// fields from config.get, so a direct host call is required.
func secret(key string) (string, error) {
	reply, _, err := sdk.Call(sdk.HostRequest{Op: "secrets.get", Key: key}, nil)
	if err != nil {
		return "", err
	}
	return reply.Value, nil
}

type options struct {
	Plain         string
	Password      string
	OldPassword   string
	ParsePassword string
	Position      wm.Position
	Verify        bool
	Force         bool
}

func loadOptions(cfg map[string]any, getSecret func(string) (string, error)) (options, error) {
	opt := options{
		Plain:    settingString(cfg, "watermark"),
		Position: wm.PositionFrom(settingString(cfg, "position")),
		Verify:   settingBool(cfg, "verifyPlain"),
		Force:    settingBool(cfg, "force"),
	}
	pwd, err := getSecret("password")
	if err != nil {
		return opt, fmt.Errorf("读取水印密码失败：%v", err)
	}
	old, err := getSecret("oldPassword")
	if err != nil {
		return opt, fmt.Errorf("读取旧密码失败：%v", err)
	}
	parsePwd, err := getSecret("parsePassword")
	if err != nil {
		return opt, fmt.Errorf("读取解析密码失败：%v", err)
	}
	opt.Password = pwd
	opt.OldPassword = old
	opt.ParsePassword = parsePwd
	return opt, nil
}

// resolvedOldPassword falls back to the current password when no separate
// old one is stored. It stays out of options so response data can report
// accurately whether the user actually configured an old password.
func resolvedOldPassword(opt options) string {
	if opt.OldPassword != "" {
		return opt.OldPassword
	}
	return opt.Password
}

func run(req sdk.Request, d deps) (sdk.Response, error) {
	cmd := command(req.Command)
	switch cmd {
	case cmdAdd, cmdParse, cmdUpdate, cmdDelete:
	default:
		return sdk.Response{}, fmt.Errorf("未知命令 %q", req.Command)
	}

	doc, err := req.OpenDocument()
	if err != nil {
		return sdk.Response{}, err
	}
	cfg, err := d.config()
	if err != nil {
		return sdk.Response{}, fmt.Errorf("读取插件设置失败：%v", err)
	}
	opt, err := loadOptions(cfg, d.secret)
	if err != nil {
		return sdk.Response{}, err
	}

	// Password rules: embedding always needs a non-empty one; reading and
	// removing accept an empty password for legacy watermarks.
	if cmd == cmdAdd || cmd == cmdUpdate {
		if strings.TrimSpace(opt.Password) == "" {
			return sdk.Response{}, fmt.Errorf("请先设置非空的水印密码")
		}
		if strings.TrimSpace(opt.Plain) == "" {
			return sdk.Response{}, fmt.Errorf("请先填写水印明文")
		}
	}

	preview := req.ArgBool("dryRun")
	useDisk := req.ActiveSpace != "" && doc.Path != ""
	if cmd != cmdParse && !useDisk {
		return sdk.Response{}, fmt.Errorf("无法确定文档所属空间或路径，请先保存文档")
	}
	var src []byte
	var meta sdk.SpaceFileMeta
	if useDisk {
		src, meta, err = d.read(req.ActiveSpace, doc.Path)
		if err != nil {
			return sdk.Response{}, fmt.Errorf("读取 %s 失败：%v", doc.Path, err)
		}
		if cmd != cmdParse && !preview && meta.Dirty {
			return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再操作水印")
		}
	} else {
		src = []byte(doc.Text)
	}

	text := string(src)
	oldPwd := resolvedOldPassword(opt)
	passwords := [][]byte{[]byte(opt.Password)}
	if oldPwd != opt.Password {
		passwords = append(passwords, []byte(oldPwd))
	}
	// Parsing is the one command that is commonly run with someone else's
	// password. A dedicated field keeps that value from replacing the stored
	// watermark password used by add/update. Leaving it empty preserves the
	// legacy empty-password behaviour and the fallback to the stored password.
	if cmd == cmdParse && opt.ParsePassword != "" {
		passwords = [][]byte{[]byte(opt.ParsePassword)}
	}
	verify := ""
	if opt.Verify {
		verify = opt.Plain
	}

	switch cmd {
	case cmdParse:
		fs := wm.Scan(text, passwords, verify)
		return parseResponse(doc.Path, fs, opt, wm.FindRuns(text)), nil
	case cmdAdd:
		text, err = wm.Add(text, opt.Plain, []byte(opt.Password), opt.Position)
	case cmdUpdate:
		oldPasswords := [][]byte{[]byte(oldPwd)}
		if opt.Password != oldPwd {
			oldPasswords = append(oldPasswords, []byte(opt.Password))
		}
		_, text, err = wm.Update(text, opt.Plain, oldPasswords, []byte(opt.Password), opt.Position, opt.Force)
	case cmdDelete:
		var runs, chars int
		text, runs, chars = wm.Delete(text, passwords, verify, opt.Force)
		if runs == 0 || text == string(src) {
			return sdk.Response{
				Toast:  "未发现可删除的水印",
				Status: "无需调整",
				Data:   reportData(doc.Path, cmd, opt, 0, 0),
			}, nil
		}
		if preview {
			return mutateResponse(cmd, doc.Path, opt, 0, chars), nil
		}
		return writeBack(doc.Path, req.ActiveSpace, src, text, meta, d.write,
			mutateResponse(cmd, doc.Path, opt, 0, chars))
	}
	if err != nil {
		return sdk.Response{}, err
	}
	if text == string(src) {
		return sdk.Response{}, fmt.Errorf("水印操作未改变文档内容")
	}
	if preview {
		return mutateResponse(cmd, doc.Path, opt, len(wm.FindRuns(text)), 0), nil
	}
	return writeBack(doc.Path, req.ActiveSpace, src, text, meta, d.write,
		mutateResponse(cmd, doc.Path, opt, len(wm.FindRuns(text)), 0))
}

func writeBack(path, spaceID string, src []byte, text string, meta sdk.SpaceFileMeta,
	write func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error),
	base sdk.Response) (sdk.Response, error) {
	if _, err := write(spaceID, path, []byte(text), meta.SHA256, meta.ModTimeUnixNano); err != nil {
		switch {
		case sdk.Is(err, sdk.CodeDirty):
			return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再操作水印")
		case sdk.Is(err, sdk.CodeConflict):
			return sdk.Response{}, fmt.Errorf("文档已被其他地方修改，已放弃写回")
		}
		return sdk.Response{}, fmt.Errorf("写回失败：%v", err)
	}
	return base, nil
}

func parseResponse(path string, fs []wm.Finding, opt options, all []wm.Run) sdk.Response {
	data := reportData(path, cmdParse, opt, len(fs), 0)
	data["runsFound"] = len(all)
	if len(fs) == 0 {
		hint := "请确认密码"
		if opt.ParsePassword == "" {
			hint += "；可在插件设置里输入「解析密码」后点「解析盲水印」按钮"
		} else {
			hint += "；可点「移除」后重新输入「解析密码」再解析"
		}
		if opt.Verify {
			hint += "，并确认「水印明文」与水印一致"
		}
		return sdk.Response{
			Markdown: fmt.Sprintf("## 盲水印解析\n\n`%s` 中未找到可解码的水印。%s。\n", path, hint),
			Toast:    "未找到可解码的水印",
			Status:   "未找到水印",
			Data:     data,
		}
	}
	rows := make([][]string, 0, len(fs))
	for i, f := range fs {
		rows = append(rows, []string{
			strconv.Itoa(i + 1),
			strconv.Itoa(f.Start),
			strconv.Itoa(f.Bits),
			f.Plain,
		})
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## 盲水印解析\n\n`%s` · 解出 %d 段水印。\n\n", path, len(fs))
	b.WriteString(sdk.Table([]string{"#", "起始位置（字符）", "bit 数", "明文"}, rows))
	b.WriteString("\n> 水印算法不提供完整性校验，解出内容只表示「用当前密码可解出」，不能证明来源可信。\n")
	if opt.Verify {
		b.WriteString("\n> 已开启明文校验：仅展示与设置中「水印明文」完全一致的结果。\n")
	}
	return sdk.Response{
		Markdown: b.String(),
		Toast:    fmt.Sprintf("解出 %d 段水印", len(fs)),
		Status:   fmt.Sprintf("解出 %d 段", len(fs)),
		Data:     data,
	}
}

func mutateResponse(cmd command, path string, opt options, runs, chars int) sdk.Response {
	data := reportData(path, cmd, opt, runs, chars)
	verb := map[command]string{cmdAdd: "添加", cmdUpdate: "修改", cmdDelete: "删除"}[cmd]
	summary := fmt.Sprintf("已%s水印", verb)
	if chars > 0 {
		summary += fmt.Sprintf("，%d 个不可见字符", chars)
	}
	return sdk.Response{
		Toast:  summary,
		Status: summary,
		Data:   data,
	}
}

func reportData(path string, cmd command, opt options, runs, chars int) map[string]any {
	return map[string]any{
		"path":             path,
		"command":          string(cmd),
		"position":         string(opt.Position),
		"passwordSet":      opt.Password != "",
		"oldPasswordSet":   opt.OldPassword != "",
		"parsePasswordSet": opt.ParsePassword != "",
		"plainBytes":       len([]byte(opt.Plain)),
		"verify":           opt.Verify,
		"force":            opt.Force,
		"runs":             runs,
		"chars":            chars,
	}
}

func settingString(cfg map[string]any, key string) string {
	s, _ := cfg[key].(string)
	return s
}

func settingBool(cfg map[string]any, key string) bool {
	switch v := cfg[key].(type) {
	case bool:
		return v
	case string:
		b, _ := strconv.ParseBool(strings.TrimSpace(v))
		return b
	default:
		return false
	}
}
