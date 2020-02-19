package config

import (
	"os"
)

const (
	Separator    = "."
	ParamPrefix  = "--"
	GlobalRegion = "Global"
)

type AuthMode string
const (
	AKSK       AuthMode = "AKSK"
	XAuthToken AuthMode = "token"
	OBS_AKSK   AuthMode = "OBS_AKSK"
	STS_TOKEN  AuthMode = "stsToken"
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
