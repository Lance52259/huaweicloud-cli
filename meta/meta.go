package meta

import (
	"hwcloudcli/util"
	"os"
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

func SetDefaultPath() {
	if util.IsWindows() {
		SetRootPath(util.GetHomePath() + "\\.hcloud\\")
		SetMetadataPath(GetRootPath() + MetaDataName + "\\")
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "\\")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "\\")
	} else {
		SetRootPath(util.GetHomePath() + "/.hcloud/")
		SetMetadataPath(GetRootPath() + MetaDataName + "/" )
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "/")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "/")
	}
}

