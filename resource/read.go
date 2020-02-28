/*
用 go-bindata 将元数据打包到exe中 命令如下
go-bindata -o resource/resource.go -pkg resource metaFile/...

-o 指定输出文件路径和文件名  -pkg 指定包  最后是元数据的存放目录 ...表示一路打包 包括子目录

*/

package resource

import (
	"fmt"
)

func ReadYaml(fileName string) ([]byte, error) {
	data, err := Asset(fileName)
	if err != nil {
		return nil, fmt.Errorf("read template error")
	}

	return data, nil
}

func GetChildMember(dir string) ([]string, error){
	child , err := AssetDir(dir)
	if nil != err {
		return nil, fmt.Errorf("get child failed")
	}

	return child, nil
}