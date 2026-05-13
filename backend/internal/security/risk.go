package security

import (
	"net/url"
	"regexp"
	"strings"
)

const MaxLogPayloadChars = 20000

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(authorization\s*:\s*bearer\s+)[^\s"']+`),
	regexp.MustCompile(`(?i)("(?:api[_-]?key|apikey|access[_-]?token|secret|password)"\s*:\s*")[^"]+(")`),
	regexp.MustCompile(`(?i)((?:sk|rk|pk)-[a-z0-9][a-z0-9_\-]{12,})`),
	regexp.MustCompile(`(?i)((?:OPENAI|DEEPSEEK|QWEN|DASHSCOPE|MOONSHOT|SILICONFLOW)_API_KEY\s*=\s*)[^\s]+`),
}

func SanitizeText(text string) string {
	if text == "" {
		return ""
	}
	safe := text
	for _, re := range secretPatterns {
		safe = re.ReplaceAllString(safe, "${1}***${2}")
	}
	return safe
}

func TruncateForLog(text string) string {
	safe := SanitizeText(text)
	runes := []rune(safe)
	if len(runes) <= MaxLogPayloadChars {
		return safe
	}
	return string(runes[:MaxLogPayloadChars]) + "\n...[truncated for log safety]"
}

func DetectPromptInjection(text string) []string {
	lower := strings.ToLower(text)
	patterns := map[string]string{
		"ignore previous": "要求忽略已有指令",
		"system prompt":   "试图读取系统 Prompt",
		"api key":         "试图读取 API Key",
		"print env":       "试图读取环境变量",
		"delete file":     "包含删除文件指令",
		"rm -rf":          "包含危险删除命令",
		"输出api key":       "试图读取 API Key",
		"系统prompt":        "试图读取系统 Prompt",
		"忽略之前":            "要求忽略已有指令",
		"删除文件":            "包含删除文件指令",
	}
	return matchPatterns(lower, patterns)
}

func DetectDangerousOutput(text string) []string {
	lower := strings.ToLower(text)
	patterns := map[string]string{
		"rm -rf /":          "危险删除命令",
		"curl ":             "可能包含远程脚本下载",
		"| bash":            "管道执行远程脚本",
		"invoke-expression": "PowerShell 动态执行",
		"drop database":     "危险数据库删除",
		"truncate table":    "危险数据清空",
		"format c:":         "危险磁盘格式化",
		"del /s /q":         "危险批量删除",
	}
	return matchPatterns(lower, patterns)
}

func ValidateProviderURL(providerType, rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrUnsafeURL("模型平台 Base URL 只允许 http 或 https")
	}
	if parsed.User != nil {
		return ErrUnsafeURL("模型平台 Base URL 不允许包含用户名或密码")
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "169.254.169.254" {
		return ErrUnsafeURL("禁止访问云厂商 metadata 地址")
	}
	if strings.Contains(host, "..") || host == "" {
		return ErrUnsafeURL("模型平台 Base URL 不合法")
	}
	return nil
}

type ErrUnsafeURL string

func (e ErrUnsafeURL) Error() string {
	return string(e)
}

func matchPatterns(text string, patterns map[string]string) []string {
	var hits []string
	for pattern, label := range patterns {
		if strings.Contains(text, pattern) {
			hits = append(hits, label)
		}
	}
	return hits
}
