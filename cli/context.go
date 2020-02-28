package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"net/http"
	"sort"
)

type Context struct {
	command      *Command
	inputParams  []string                /* 参数列表字符串 */
	innerParams  []string                /* 内部参数列表字符串 */
	options      []string                /* 选项列表字符串 */
	pathParams   []string                /* 在path中的参数字符串 */
	bodyParams   []string                /* 在body中的参数字符串 */
	queryParams  []string                /* 在query中的参数字符串 */
	headerParams []string                /* 在header中的参数字符串 */
	formData     []string                /* 在formdata中的参数字符串 */

	jsonInput    map[string]interface{}   /* 添加json 输入 */
	profile      *config.Profile          /* 当前配置 */
	cliRequest   *meta.CLIRequest              /* cli 构造的 request */
	cliResponse  *http.Response           /* cli 请求的response */

	region      string                    /* 命令当前region */
	projectId   string                    /* 操作的projectId */
	isHelp       bool                     /* 是否帮助 */
}

/*

*/
func (ctx *Context) transformInputParams(inputParams []string) (err error) {

	/* parse params and options */
	for index := 0; index < len(inputParams); index++ {

		if isNoValueParam(inputParams[index]) {
			continue
		}

		item, paramPosition, err := transformParam(inputParams[index], ParamsLib, OptionsLib)
		if nil != err {
			return err
		}

		switch paramPosition {
		case BODY:
			ctx.bodyParams = append(ctx.bodyParams, item)
		case OPTION:
			ctx.options = append(ctx.options, item)
		case PATH:
			ctx.pathParams = append(ctx.pathParams, item)
		case QUERY:
			ctx.queryParams = append(ctx.queryParams, item)
		case HEADER:
			ctx.headerParams = append(ctx.headerParams, item)
		case FORM_DATA:
			ctx.formData = append(ctx.formData, item)
		default:
			return fmt.Errorf("invalid positon %s", item)
		}
	}

	jsonInputMap, err := getInputJsonFile(inputParams)
	if nil != err {
		return err
	}

	/* sort body params */
	sort.Strings(ctx.bodyParams)
	ctx.jsonInput = jsonInputMap
	ctx.inputParams = inputParams

	return
}