package clitemplate

import (
	"../config"
	"../util"
	"encoding/json"
	"fmt"
	"github.com/go-openapi/swag"
	"io/ioutil"
	"os"
	"strings"
)

type RequestHeader struct {
	contentType string
	authToken   string
}

type Request struct {
	Schema string                 `json:"schema"`
	Host   string                 `json:"host"`
	Path   string                 `json:"path"`
	Method string                 `json:"method"`
	Header RequestHeader          `json:"header"`
	Body   map[string]interface{} `json:"body"`
}

type CliTemplate struct {
	Description string                 `json:"description"`
	Params      []config.InnerParam
	Request     Request                `json:"request"`
	Output      map[string]interface{} `json:"output"`
	Wait        Request                `json:"wait"`
}

type ParamTest struct {
	name map[string]interface{}
}

func isPathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if nil == err {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func parseSwagger(filename string)(jsnMap map[string]interface{}, err error) {
	data, err := ioutil.ReadFile(filename)
	if nil != err {
		util.LogError(err.Error())
		return nil, err
	}

	/* swagger的标准格式转化成json */
	yml, err := swag.BytesToYAMLDoc(data)
	if nil != err {
		util.LogError(err.Error())
		return nil, err
	}

	jsn, err := swag.YAMLToJSON(yml)
	if nil != err {
		util.LogError(err.Error())
		return nil, err
	}

	jsnMap = make(map[string]interface{})
	if err := json.Unmarshal(jsn, &jsnMap); nil != err {
		util.LogError(err.Error())
		return nil, err
	}

	return jsnMap, nil
}

func parseHost(jsnMap map[string]interface{}, cli *CliTemplate) {
	if nil != jsnMap["host"] {
		cli.Request.Host = jsnMap["host"].(string)
	}

	if nil != jsnMap["schemes"] {
		for _, schema := range jsnMap["schemes"].([]interface{}) {
			cli.Request.Schema = schema.(string)
			break
		}
	}

	if (nil != jsnMap["servers"]) && ("" == cli.Request.Schema) && ("" == cli.Request.Host) {
		/* servers:
		- url: 'https://servicestageTest.{region}.myhuaweicloud.com/v1' */
		for _, server := range jsnMap["servers"].([]interface{}) {
			if "" != server.(map[string]interface{})["url"] {
				serverValue := server.(map[string]interface{})["url"].(string)
				serverArr := strings.Split(serverValue, ":")
				cli.Request.Schema = serverArr[0]
				cli.Request.Host = serverArr[1][2:]
				break
			}
		}
	}
}

func setCliParamByMethod(jsnMap map[string]interface{}, cli *CliTemplate, path string, paths map[string]interface{}) {
	if methodValue, ok := paths[path].(map[string]interface{}); ok {
		cli.Request.Path = path
		for method := range methodValue {
			var paramTests = make([]ParamTest, 100)
			yamlName, description := setCliParam(jsnMap, paramTests, path, method)
			cli.Request.Method = method
			cli.Description = description
			makeApiCliTemplate(jsnMap, cli, yamlName, paramTests)
		}
	}
}

func makeServiceCliTemplate (filename string) (err error){
	var cli CliTemplate

	jsnMap, err := parseSwagger(filename)
	if nil != err {
		util.LogError(err.Error())
		return err
	}

	parseHost(jsnMap, &cli)

	if paths, ok := jsnMap["paths"].(map[string]interface {}); ok {
		for path := range paths {
			isSucceed := replaceApiReference(jsnMap, &cli, path)
			if !isSucceed {
				continue
			}

		    setCliParamByMethod(jsnMap, &cli, path, paths)
		}
	}

	return nil
}

var UpdateMetaDataFromApiExplorer = false /* 这个变量控制是从api explorer获取cli的元数据还是从api swagger生成cli的元数据 */
func Generate() {
	if UpdateMetaDataFromApiExplorer {
		updateMetaData()
		return
	}
	dir, err := os.Getwd()
	if nil != err {
		//log.Println(err)
		return
	}

	pathname, err := ioutil.ReadDir(dir)
	if nil != err {
		fmt.Println(err)
		return
	}
    for _, filename := range pathname {
    	if !filename.IsDir() {
    		if !strings.HasSuffix(filename.Name(), ".yaml") {
    			continue
			}
			err = makeServiceCliTemplate(filename.Name())
			if nil != err {
				fmt.Println(err)
				return
			}
		}
	}

	fmt.Println("generate cli yaml successfully")
}