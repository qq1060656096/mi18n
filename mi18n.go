package mi18n

import (
	"context"
	"encoding/json"
	"io/fs"
	"path/filepath"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// I18n 国际化结构体，提供多语言翻译功能
type I18n struct {
	bundle      *i18n.Bundle // i18n 包的翻译包
	defaultLang string       // 默认语言代码
	mu          sync.RWMutex // 读写锁，保证并发安全
}

// New 创建一个新的 I18n 实例
// localeDir: 本地化文件目录路径
// defaultLang: 默认语言代码（如 "zh", "en" 等）
// 返回: 初始化完成的 I18n 实例
func New(localeDir string, defaultLang string) *I18n {
	// 创建新的翻译包，指定默认语言
	b := i18n.NewBundle(language.Make(defaultLang))

	// 注册各种格式的解析器
	b.RegisterUnmarshalFunc("toml", unmarshalTOML)
	b.RegisterUnmarshalFunc("json", unmarshalJSON)
	b.RegisterUnmarshalFunc("yaml", unmarshalYAML)
	b.RegisterUnmarshalFunc("yml", unmarshalYAML)

	// 初始化 I18n 实例
	m := &I18n{
		bundle:      b,
		defaultLang: defaultLang,
	}

	// 加载指定目录下的所有本地化文件
	m.loadDir(localeDir)
	return m
}

// T 翻译文本
//
// lang = 语言
// key = 原文本
// data = 模板变量
//
// 找不到翻译 → 返回 key
// T 方法根据指定的语言和键获取翻译文本
// lang: 目标语言代码，如果为空则使用默认语言
// key: 翻译键名
// data: 模板数据，用于替换翻译文本中的占位符
// 返回: 翻译后的文本，如果翻译失败则返回键名
func (m *I18n) T(lang, key string, data map[string]any) string {
	// 获取读锁，确保并发安全
	m.mu.RLock()
	// 在函数结束时释放读锁
	defer m.mu.RUnlock()

	// 如果没有指定语言，使用默认语言
	if lang == "" {
		lang = m.defaultLang
	}

	// 创建新的本地化器实例
	// 参数: 翻译包、目标语言、默认语言
	localizer := i18n.NewLocalizer(
		m.bundle,
		normalizeLang(lang),
		m.defaultLang,
	)

	// 使用本地化器获取翻译文本
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		// 设置默认消息，当翻译不存在时使用
		DefaultMessage: &i18n.Message{
			ID:    key, // 消息ID
			Other: key, // 默认文本
		},
		// 传入模板数据用于占位符替换
		TemplateData: data,
	})

	// 如果翻译出错或结果为空，返回原始键名
	if err != nil || msg == "" {
		return key
	}

	// 返回翻译后的文本
	return msg
}

// TCtx 从 context 中获取语言并翻译文本
// ctx: 包含语言信息的 context
// key: 要翻译的文本键
// data: 模板变量，用于动态替换翻译内容中的占位符
// 返回: 翻译后的文本，如果找不到翻译则返回 key
func (m *I18n) TCtx(ctx context.Context, key string, data map[string]any) string {
	lang := Lang(ctx)
	if lang == "" {
		lang = m.defaultLang
	}
	return m.T(lang, key, data)
}

// normalizeLang 规范化语言代码
// 将带区域代码的语言（如 "zh-CN"）转换为基本语言代码（如 "zh"）
// lang: 原始语言代码
// 返回: 规范化后的语言代码
func normalizeLang(lang string) string {
	for i, c := range lang {
		if c == '-' {
			return lang[:i]
		}
	}
	return lang
}

// loadDir 加载指定目录下的所有本地化文件
// dir: 本地化文件目录路径
func (m *I18n) loadDir(dir string) {
	// 扫描目录中的所有本地化文件
	files, err := scanLocaleFiles(dir)
	if err != nil {
		panic(err)
	}

	// 逐个加载本地化文件到翻译包中
	for _, f := range files {
		_, err := m.bundle.LoadMessageFile(f)
		if err != nil {
			panic(err)
		}
	}
}

// scanLocaleFiles 扫描指定目录中的所有本地化文件
// 支持的文件格式: .toml, .json, .yaml, .yml
// dir: 要扫描的目录路径
// 返回: 找到的本地化文件路径列表和可能的错误
func scanLocaleFiles(dir string) ([]string, error) {
	var files []string

	// 遍历目录中的所有文件
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if d.IsDir() {
			return nil
		}

		// 检查文件扩展名是否为支持的格式
		switch filepath.Ext(path) {
		case ".toml", ".json", ".yaml", ".yml":
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// unmarshalJSON JSON 格式解析器
// data: 要解析的 JSON 字节数据
// v: 解析结果的目标对象
// 返回: 解析过程中可能出现的错误
func unmarshalJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// unmarshalYAML YAML 格式解析器
// data: 要解析的 YAML 字节数据
// v: 解析结果的目标对象
// 返回: 解析过程中可能出现的错误
func unmarshalYAML(data []byte, v any) error {
	return yaml.Unmarshal(data, v)
}

// unmarshalTOML TOML 格式解析器
// data: 要解析的 TOML 字节数据
// v: 解析结果的目标对象
// 返回: 解析过程中可能出现的错误
func unmarshalTOML(data []byte, v any) error {
	return toml.Unmarshal(data, v)
}
