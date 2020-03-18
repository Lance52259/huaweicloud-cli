package cli

import (
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func parseResponseBody(response *http.Response, jsonMap map[string]interface{}) error {
	if  !isSuccess(response.StatusCode) {
		fmt.Println(response)
		return fmt.Errorf("do http request failed")
	}

	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return err
	}

	defer func() {
		if nil != response {
			err = response.Body.Close()
		}
	}()

	if 0 == len(string(bodyByte)) {
		fmt.Println("body is empty")
		return fmt.Errorf("body is empty")
	}

	err = util.ConvertStrToMap(string(bodyByte), &jsonMap)
	if nil != err {
		fmt.Println()
		fmt.Println(string(bodyByte))
		return err
	}

	return nil
}

func parseOperations(response *http.Response) (operations []string, apiCount float64, err error) {
	var jsonMap = make(map[string]interface{})
	err = parseResponseBody(response, jsonMap)
	if nil != err {
		return
	}

	result, ok := jsonMap["result"].(map[string]interface{})
	if !ok {
		return
	}

	apis, ok := result["apis"].([]interface{})
	if !ok {
		return
	}

	for index := 0; index < len(apis); index++ {
		if api, ok := apis[index].(map[string]interface{}); ok {
			if operation, ok := api["name"].(string); ok {
				operations = append(operations, operation)
			}
		}

		if count, isExist := result["count"].(float64); isExist {
			apiCount = count
		}
	}

	return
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

func getOperationsFromRemote(fileName string, service string) ([]string, error) {
	var operations []string
	var pageNum float64

	pageNum = 1
	/* one page 100 api info, one request one page */
	for {
		url := "https://apiexplorer.developer.huaweicloud.com/v1/apis?productshort=" + getServiceName(service) + "&pageno=" + strconv.FormatFloat(pageNum, 'f', -1, 64) + "&pagesize=100"
		response, err := http.Get(url)
		if nil != err {
			return nil, fmt.Errorf("Get operations failed, please access https://support.huaweicloud.com/cli/" + service + ".html for more information")
		}

		apis, apiCount, err := parseOperations(response)
		if nil != err {
			return nil, err
		}

		operations = append(operations, apis...)
		if apiCount <= pageNum * 100 {
			break
		}
		pageNum++
	}

	serviceList := meta.ItemList{}
	serviceList.UpdateTime = time.Now().Unix()
	serviceList.Items = operations
	meta.WriteLocalCache(fileName, serviceList)

	return operations, nil
}

func parseServices(resultMap map[string]interface{}, services []string) []string {
	serviceArr, ok := resultMap["products"].([]interface{})
	if !ok {
		return nil
	}

	for index := 0; index < len(serviceArr); index++ {
		if serviceMap, ok := serviceArr[index].(map[string]interface{}); ok {
			if serviceName, isExist := serviceMap["productshort"].(string); isExist {
				services = append(services, strings.ToLower(serviceName))
			}
		}
	}

	return services
}