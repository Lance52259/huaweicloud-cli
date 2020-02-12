package clitemplate

import (
	"../util"
	"fmt"
	"io/ioutil"
	"net/http"
	"runtime"
	"strings"
)

const (
	RESULT = "result"
)

func restInvokeApi(url string) (*http.Response, error) {
	request, err := http.NewRequest(strings.ToUpper("GET"), url, nil)
	if nil != err {
		return nil, err
	}

	request.URL.Scheme = "https"
	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
	request.Header.Add("content-type", "application/json")

	client := http.DefaultClient
	response, err := client.Do(request)
	if nil != err {
		return nil, err
	}

	return response, err
}

func getApiParam(apiMap map[string]interface{}, key string) string {
	if value,ok := apiMap[key].(string); ok {
		return value
	}

	return ""
}

func makeCliTemplate(cli *CliTemplate, jsonMap map[string]interface{}) error {

	if paths, ok := jsonMap["paths"].(map[string]interface {}); ok {
		for path := range paths {
			isSucceed := replaceApiReference(jsonMap, cli, path)
			if !isSucceed {
				continue
			}

			setCliParamByMethod(jsonMap, cli, path, paths)
		}
	}

	return nil
}

func dealApiResponse(service string, response *http.Response) error {
	var jsonMap = make(map[string]interface{})

	err := dealResponseBody(response, jsonMap)
	if nil != err {
		return err
	}

	var cli CliTemplate
	cli.Request.Host = strings.ToLower(service)
	err = makeCliTemplate(&cli, jsonMap[RESULT].(map[string]interface{}))
	if nil != err {
		return err
	}

    return nil
}

func isSuccess(response *http.Response) bool {
	return response.StatusCode >= 200 && response.StatusCode < 300
}

func dealResponseBody(response *http.Response, jsonMap map[string]interface{}) error {
	if  !isSuccess(response) {
		fmt.Println(response)
		return fmt.Errorf("do http request failed")
	}

	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if 0 == len(string(bodyByte)) {
		fmt.Println("body is empty")
		return fmt.Errorf("body is empty")
	}

	err = util.ConvertStrToMap(string(bodyByte), &jsonMap)
	if nil != err {
		fmt.Println()
		fmt.Println(string(bodyByte))
		util.LogError(string(bodyByte))
		return err
	}

	return nil
}

func getAndDealApiInfo(api interface{}, service string) error {
	if api, ok := api.(map[string]interface{}); ok {
		response, err := restInvokeApi("https://apiexplorer.developer.huaweicloud.com/v2/api?productshort=" + service + "&apiname=" + getApiParam(api, "name") + "&region_id=" + getApiParam(api, "region_id"))
		if nil != err {
			return err
		}

		err = dealApiResponse(service, response)
		if nil != err {
			return err
		}
	}

	return nil
}

func dealSingleServiceResponse(service string, response *http.Response) error {
	var jsonMap = make(map[string]interface{})
	err := dealResponseBody(response, jsonMap)
	if nil != err {
		return err
	}

	if result, ok := jsonMap[RESULT].(map[string]interface{}); ok {
		if apis, isExist := result["apis"].([]interface{}); isExist {
			for index := 0; index < len(apis); index++ {
				if err := getAndDealApiInfo(apis[index], service); nil != err {
					return err
				}
			}
		}
	}

	return nil
}

func collectServices(serviceType map[string]interface{}, service []string) []string {
	if products, ok := serviceType["products"].([]interface{}); ok {
		for j := 0; j < len(products); j++ {
			if product, ok := products[j].(map[string]interface{}); ok {
				if productShort, ok := product["productshort"].(string); ok {
					service = append(service, productShort)
				}
			}
		}
	}

	return service
}

func dealAllServicesResponse(response *http.Response) ([]string, error) {
	var service []string
	var jsonMap = make(map[string]interface{})
	err := dealResponseBody(response, jsonMap)
	if nil != err {
		return nil, err
	}

	if result, ok := jsonMap[RESULT].([]interface{}); ok {
		for i := 0; i < len(result); i++ {
			if serviceType, ok := result[i].(map[string]interface{}); ok {
	            service = collectServices(serviceType, service)
			}
		}
	}

	return service, nil
}

func getAllServices() ([]string, error) {

	url := "https://apiexplorer.developer.huaweicloud.com/v1/product"
	response, err := restInvokeApi(url)
	if nil != err {
		fmt.Println(err.Error())
		return nil, err
	}

	return dealAllServicesResponse(response)
}

func getServiceName(service string) string {
	var name string

	space := " "

	if strings.Contains(service, space) {
		arr := strings.Split(service, space)
		for i := 0; i < len(arr); i++ {
			name += arr[i]
			if i != len(arr) - 1 {
				name +="%20"
			}
		}

	} else {
		name = service
	}

	return name
}

func updateMetaData() {
	var url string

	services, err := getAllServices()
    if nil != err {
    	fmt.Println(err)
    	return
	}

	for index := 0; index < len(services); index++ {
		url = "https://apiexplorer.developer.huaweicloud.com/v1/apis?productshort=" + getServiceName(services[index]) + "&pageno=1&pagesize=100"
		response, err := restInvokeApi(url)
		if nil != err {
			fmt.Println(err.Error())
			return
		}

		err = dealSingleServiceResponse(services[index], response)
		if nil != err {
			fmt.Println(err.Error())
			return
		}
	}
	fmt.Println("generate cli yaml successfully")

}