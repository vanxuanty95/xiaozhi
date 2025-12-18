package core

import (
	"fmt"
	"strings"
)

// systemLang returns a normalized primary language code like "en", "zh", "vi".
// Preference: HTTP Accept-Language header (if present) > stored device language.
func (h *ConnectionHandler) systemLang() string {
	lang := ""
	if h != nil && h.headers != nil {
		// Header map keeps original-cased keys from net/http; be defensive.
		if v := h.headers["Accept-Language"]; v != "" {
			lang = v
		} else if v := h.headers["accept-language"]; v != "" {
			lang = v
		}
	}
	if lang == "" && h != nil {
		lang = h.deviceLanguage
	}
	return normalizePrimaryLang(lang)
}

func normalizePrimaryLang(lang string) string {
	lang = strings.TrimSpace(strings.ToLower(lang))
	if lang == "" {
		return "en"
	}
	// Accept-Language: "en-US,en;q=0.9,vi;q=0.8"
	langParts := strings.Split(lang, ",")
	if len(langParts) > 0 {
		primary := strings.TrimSpace(langParts[0])
		primary = strings.Split(primary, ";")[0]
		primary = strings.Split(primary, "-")[0]
		primary = strings.Split(primary, "_")[0]
		if primary != "" {
			return primary
		}
	}
	return "en"
}

// L returns a localized string for spoken system messages.
// If no translation exists, falls back to English.
//
// Note: args are strings (not ...any) to avoid `go vet` treating this as a printf-like function.
func (h *ConnectionHandler) L(key string, args ...string) string {
	lang := h.systemLang()

	templates, ok := systemMessages[key]
	if !ok {
		// Unknown key: best-effort fallback so we don't speak empty text.
		return key
	}

	tpl := templates[lang]
	if tpl == "" {
		tpl = templates["en"]
	}
	if tpl == "" {
		// Last resort
		tpl = key
	}

	if len(args) == 0 {
		return tpl
	}
	return fmt.Sprintf(tpl, toAnySlice(args)...)
}

func toAnySlice(ss []string) []any {
	out := make([]any, 0, len(ss))
	for _, s := range ss {
		out = append(out, s)
	}
	return out
}

var systemMessages = map[string]map[string]string{
	"already_using_agent": {
		"en": "You are already using this agent",
		"zh": "你已经在使用这个智能体了",
		"vi": "Bạn đang sử dụng tác nhân này rồi",
	},
	"switch_agent_failed_param": {
		"en": "Switch agent failed: parameter format error",
		"zh": "切换智能体失败：参数格式错误",
		"vi": "Chuyển tác nhân thất bại: sai định dạng tham số",
	},
	"switch_agent_failed_device_info": {
		"en": "Switch agent failed: unable to get device information",
		"zh": "切换智能体失败：无法获取设备信息",
		"vi": "Chuyển tác nhân thất bại: không thể lấy thông tin thiết bị",
	},
	"switch_agent_failed_agent_list": {
		"en": "Switch agent failed: unable to get agent list",
		"zh": "切换智能体失败：无法获取智能体列表",
		"vi": "Chuyển tác nhân thất bại: không thể lấy danh sách tác nhân",
	},
	"switched_to_agent": {
		"en": "Switched to %s",
		"zh": "已切换到%s",
		"vi": "Đã chuyển sang %s",
	},
	"switched_to_new_agent": {
		"en": "Switched to new agent",
		"zh": "已切换到新的智能体",
		"vi": "Đã chuyển sang tác nhân mới",
	},
	"no_corresponding_agent_found": {
		"en": "No corresponding agent found",
		"zh": "未找到对应的智能体",
		"vi": "Không tìm thấy tác nhân tương ứng",
	},
	"voice_switch_failed_no_voice": {
		"en": "Voice switch failed, no voice called %s",
		"zh": "切换声音失败：没有名为%s的声音",
		"vi": "Chuyển giọng thất bại: không có giọng %s",
	},
	"switched_to_voice": {
		"en": "Switched to voice %s",
		"zh": "已切换到声音%s",
		"vi": "Đã chuyển sang giọng %s",
	},
	"switched_to_role": {
		"en": "Switched to new role %s",
		"zh": "已切换到新角色%s",
		"vi": "Đã chuyển sang vai trò mới %s",
	},
}
