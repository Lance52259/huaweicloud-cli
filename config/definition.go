package config

import (
	"os"
)

const (
	Separator    = "."
	ParamPrefix  = "--"
	GlobalRegion = "Global"
)

var (
	RootPath     = ""
	MetadataPath = ""
	TemplatePath = ""
	CustomPath   = ""
	MetaDataName = "metaRepo"
	TemplateMeta = "template"
	CustomMeta   = "custom"
)

type InnerParam struct {
	ParamName string        `yaml:"paramName"` /* 内部参数名 */
	Alias     string        `yaml:"alias"`     /* 别名, cli输入使用 */
	Required  bool          `yaml:"required"`  /* 是否必须 */
	Position  string        `yaml:"position"`  /* 参数位置 head, path, query, body */
	ParamType string        `yaml:"paramType"` /* 参数类型 string integer boolean array object */
	Default   interface{}   `yaml:"default"`   /* 默认值 */
	EnumValue []interface{} `yaml:"enumValue"` /* 枚举值 */
	MinLength float64       `yaml:"minLength"` /* string 类型 字符串最小长度 */
	MaxLength float64       `yaml:"maxLength"` /* string 类型 字符串最大长度 */
	MinItems  float64       `yaml:"minItems"`  /* array 类型 数组成员的最小个数 */
	MaxItems  float64       `yaml:"maxItems"`  /* array 类型 数组成员的最大个数 */
	Minimum   float64       `yaml:"minimum"`   /* integer 类型 整型最小数值 */
	Maximum   float64       `yaml:"maximum"`   /* integer 类型 整型最大数值 */
	Usage string            `yaml:"usage"`     /* 使用说明 */
}

type ApiRequest struct {
	Scheme string      `yaml:"scheme"` /* 传输协议 HTTP HTTPS */
	Host   string      `yaml:"host"`   /* api 的终端节点 主机 */
	Path   string      `yaml:"path"`   /* api 资源路径 */
	Method string      `yaml:"method"` /* 请求方法 */
	Query  string      `yaml:"query"`  /* 查询参数 */
	Body   interface{} `yaml:"body"`   /* body 体 */

	AuthMode    AuthMode
	Headers     []string
	ContentType string                 /* 内容格式 默认application/json */
	Bodymap     map[string]interface{} /* body体的json map 格式 */
}

func SetRootPath(rootPath string) {
	if _, err := os.Stat(rootPath); os.IsNotExist(err) {
		err = os.MkdirAll(rootPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	RootPath = rootPath
}

func GetRootPath() string {
	return RootPath
}

func SetMetadataPath(metadataPath string) {
	if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
		err = os.MkdirAll(metadataPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	MetadataPath = metadataPath
}

func GetMetadataPath() string {
	return MetadataPath
}

func SetTemplateMetaPath(templatePath string) {
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		err = os.MkdirAll(templatePath, 0755)
		if err != nil {
			panic(err)
		}
	}

	TemplatePath = templatePath
}

func GetTemplateMetaPath() string {
	return TemplatePath
}

func SetCustomMetaPath(customPath string) {
	if _, err := os.Stat(customPath); os.IsNotExist(err) {
		err = os.MkdirAll(customPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	CustomPath = customPath
}

func GetCustomMetaPath() string {
	return CustomPath
}

var (
	FileTypes = map[string]string{
		"text/asp":          ".asp",
		"video/avi":         ".avi",
		"text/css":          ".css",
		"text/csv":          ".csv",
		"image/gif":         ".gif",
		"text/html":         ".html",
		"image/jpeg":        ".jpeg",
		"application/json":  ".json",
		"mp3":               ".audio/mp3",
		"image/png":         ".png",
		"text/xml":          ".xml",
		"text/yaml":         ".yaml",
		"application/zip":   ".zip",
		"application/gzip":  ".gz",
	}

	ContentType = map[string]string{
		"asp": "text/asp",
		"avi": "video/avi",
		"css": "text/css",
		"csv": "text/csv",
		"gif": "image/gif",
		"html": "text/html",
		"jpeg": "image/jpeg",
		"json": "application/json",
		"mp3":  "audio/mp3",
		"png":  "image/png",
		"xml":  "text/xml",
		"yaml":  "text/yaml",
		"zip":  "application/zip",
		"gz":      "application/gzip",
	}
)
