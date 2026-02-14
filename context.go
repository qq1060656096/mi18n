package mi18n

import "context"

// langKeyType 用于在 context 中存储语言信息的键类型
type langKeyType struct{}

// langKey 全局的语言键，用于在 context 中传递语言信息
var langKey = langKeyType{}

// WithLang 将语言信息写入 context
// ctx: 原始的 context
// lang: 要设置的语言代码（如 "zh", "en" 等）
// 返回: 包含语言信息的新 context
func WithLang(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, langKey, lang)
}

// Lang 从 context 中获取语言信息
// ctx: 包含语言信息的 context
// 返回: 语言代码字符串，如果未设置则返回空字符串
func Lang(ctx context.Context) string {
	if v := ctx.Value(langKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
