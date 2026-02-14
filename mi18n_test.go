package mi18n

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNew(t *testing.T) {
	// 创建临时测试目录
	tempDir := t.TempDir()

	// 创建测试文件
	testFile := filepath.Join(tempDir, "test.en.json")
	content := `[{"id": "hello", "translation": "Hello World"}]`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// 测试创建 I18n 实例
	i18n := New(tempDir, "en")
	if i18n == nil {
		t.Fatal("New() returned nil")
	}
	if i18n.defaultLang != "en" {
		t.Errorf("Expected defaultLang to be 'en', got '%s'", i18n.defaultLang)
	}
	if i18n.bundle == nil {
		t.Fatal("Bundle is nil")
	}
}

func TestT(t *testing.T) {
	tempDir := t.TempDir()

	// 创建测试文件
	testFile := filepath.Join(tempDir, "test.zh.json")
	content := `[{"id": "welcome", "translation": "欢迎 {{.Name}}"}]`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	i18n := New(tempDir, "en")

	// 测试正常翻译
	result := i18n.T("zh", "welcome", map[string]any{"Name": "张三"})
	expected := "欢迎 张三"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}

	// 测试不存在的翻译键
	result = i18n.T("zh", "nonexistent", nil)
	if result != "nonexistent" {
		t.Errorf("Expected 'nonexistent', got '%s'", result)
	}

	// 测试空语言（使用默认语言）
	result = i18n.T("", "welcome", map[string]any{"Name": "张三"})
	if result != "welcome" {
		t.Errorf("Expected 'welcome' (default language fallback), got '%s'", result)
	}

	// 测试不存在的语言
	result = i18n.T("fr", "welcome", map[string]any{"Name": "张三"})
	if result != "welcome" {
		t.Errorf("Expected 'welcome' (fallback to key), got '%s'", result)
	}
}

func TestTCtx(t *testing.T) {
	tempDir := t.TempDir()

	// 创建测试文件
	testFile := filepath.Join(tempDir, "test.zh.json")
	content := `[{"id": "greeting", "translation": "你好"}]`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	i18n := New(tempDir, "en")

	// 测试带 context 的翻译
	ctx := WithLang(context.Background(), "zh")
	result := i18n.TCtx(ctx, "greeting", nil)
	expected := "你好"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}

	// 测试空 context
	result = i18n.TCtx(context.Background(), "greeting", nil)
	if result != "greeting" {
		t.Errorf("Expected 'greeting' (default language fallback), got '%s'", result)
	}
}

func TestWithLangAndLang(t *testing.T) {
	ctx := context.Background()

	// 测试设置语言
	ctxWithLang := WithLang(ctx, "zh")
	lang := Lang(ctxWithLang)
	if lang != "zh" {
		t.Errorf("Expected 'zh', got '%s'", lang)
	}

	// 测试空 context
	lang = Lang(context.Background())
	if lang != "" {
		t.Errorf("Expected empty string, got '%s'", lang)
	}

	// 测试覆盖语言
	ctxWithLang2 := WithLang(ctxWithLang, "en")
	lang = Lang(ctxWithLang2)
	if lang != "en" {
		t.Errorf("Expected 'en', got '%s'", lang)
	}
}

func TestNormalizeLang(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"zh", "zh"},
		{"zh-CN", "zh"},
		{"en-US", "en"},
		{"en", "en"},
		{"fr-FR", "fr"},
		{"", ""},
		{"zh-Hans-CN", "zh"},
	}

	for _, test := range tests {
		result := normalizeLang(test.input)
		if result != test.expected {
			t.Errorf("normalizeLang(%s) = %s; expected %s", test.input, result, test.expected)
		}
	}
}

func TestScanLocaleFiles(t *testing.T) {
	tempDir := t.TempDir()

	// 创建测试文件
	files := map[string]string{
		"test.en.json":        `[{"id": "test", "translation": "test"}]`,
		"test.zh.toml":        `[[messages]] id="test" other="测试"`,
		"test.fr.yaml":        "- id: test\n  translation: test",
		"test.de.yml":         "- id: test\n  translation: test",
		"not-locale.txt":      "some text",
		"subdir/test.es.json": `[{"id": "test", "translation": "test"}]`,
	}

	for filename, content := range files {
		fullPath := filepath.Join(tempDir, filename)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create directory %s: %v", dir, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", fullPath, err)
		}
	}

	// 测试扫描文件
	result, err := scanLocaleFiles(tempDir)
	if err != nil {
		t.Fatalf("scanLocaleFiles() error: %v", err)
	}

	// 验证文件数量
	expectedCount := 5 // .json, .toml, .yaml, .yml, subdir/.json
	if len(result) != expectedCount {
		t.Errorf("Expected %d files, got %d", expectedCount, len(result))
	}

	// 验证文件类型
	for _, file := range result {
		ext := filepath.Ext(file)
		if ext != ".json" && ext != ".toml" && ext != ".yaml" && ext != ".yml" {
			t.Errorf("Unexpected file extension: %s", ext)
		}
	}
}

func TestUnmarshalFunctions(t *testing.T) {
	// 测试 JSON 解析
	jsonData := []byte(`{"test": "value"}`)
	var jsonResult map[string]interface{}
	err := unmarshalJSON(jsonData, &jsonResult)
	if err != nil {
		t.Errorf("unmarshalJSON error: %v", err)
	}
	if jsonResult["test"] != "value" {
		t.Errorf("JSON unmarshal failed")
	}

	// 测试 YAML 解析
	yamlData := []byte("test: value")
	var yamlResult map[string]interface{}
	err = unmarshalYAML(yamlData, &yamlResult)
	if err != nil {
		t.Errorf("unmarshalYAML error: %v", err)
	}
	if yamlResult["test"] != "value" {
		t.Errorf("YAML unmarshal failed")
	}

	// 测试 TOML 解析
	tomlData := []byte("test = \"value\"")
	var tomlResult map[string]interface{}
	err = unmarshalTOML(tomlData, &tomlResult)
	if err != nil {
		t.Errorf("unmarshalTOML error: %v", err)
	}
	if tomlResult["test"] != "value" {
		t.Errorf("TOML unmarshal failed")
	}
}

func TestMultipleLanguages(t *testing.T) {
	tempDir := t.TempDir()

	// 创建多语言文件
	files := map[string]string{
		"active.zh.json": `[{"id": "hello", "translation": "你好"}]`,
		"active.en.json": `[{"id": "hello", "translation": "Hello"}]`,
		"active.fr.json": `[{"id": "hello", "translation": "Bonjour"}]`,
	}

	for filename, content := range files {
		fullPath := filepath.Join(tempDir, filename)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", fullPath, err)
		}
	}

	i18n := New(tempDir, "en")

	// 测试不同语言
	tests := []struct {
		lang     string
		expected string
	}{
		{"zh", "你好"},
		{"en", "Hello"},
		{"fr", "Bonjour"},
		{"de", "Hello"}, // 不存在的语言，回退到默认语言
	}

	for _, test := range tests {
		result := i18n.T(test.lang, "hello", nil)
		if result != test.expected {
			t.Errorf("T(%s, hello) = %s; expected %s", test.lang, result, test.expected)
		}
	}
}

func TestTemplateData(t *testing.T) {
	tempDir := t.TempDir()

	// 创建带模板的测试文件
	testFile := filepath.Join(tempDir, "test.zh.json")
	content := `[{"id": "greet", "translation": "你好 {{.Name}}，今天是 {{.Day}}"}]`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	i18n := New(tempDir, "en")

	// 测试模板数据
	data := map[string]any{
		"Name": "张三",
		"Day":  "周一",
	}
	result := i18n.T("zh", "greet", data)
	expected := "你好 张三，今天是 周一"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}

	// 测试空数据
	result = i18n.T("zh", "greet", nil)
	expected = "你好 <no value>，今天是 <no value>"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestConcurrentAccess(t *testing.T) {
	tempDir := t.TempDir()

	// 创建测试文件
	testFile := filepath.Join(tempDir, "test.zh.json")
	content := `[{"id": "concurrent", "translation": "并发测试"}]`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	i18n := New(tempDir, "en")

	// 并发测试
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			result := i18n.T("zh", "concurrent", nil)
			if result != "并发测试" {
				t.Errorf("Expected '并发测试', got '%s'", result)
			}
			done <- true
		}()
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestEmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()

	// 测试空目录
	defer func() {
		if r := recover(); r != nil {
			// 空目录应该不会 panic，只是没有翻译文件
			t.Errorf("Empty directory caused panic: %v", r)
		}
	}()

	i18n := New(tempDir, "en")
	if i18n == nil {
		t.Error("New() returned nil for empty directory")
	}

	// 测试翻译（应该返回键名）
	result := i18n.T("en", "test", nil)
	if result != "test" {
		t.Errorf("Expected 'test', got '%s'", result)
	}
}
