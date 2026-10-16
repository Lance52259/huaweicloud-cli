# ListRole

该接口用于查询角色列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/wise-brain-manager/role`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    每页显示的条目数量。
  --name
    optional    string    query    角色名称。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListRole --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListRole --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio ListRole --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    与第一条数据的偏移量
  limit
    integer    页面大小
  count
    integer    总数量
  data.[N].role_id
    string    角色ID。
  data.[N].name
    string    角色名称。
  data.[N].description
    string    角色描述。
  data.[N].role_business_list.[N].role_business_id
    string    角色业务配置ID。
  data.[N].role_business_list.[N].role_id
    string    角色ID。
  data.[N].role_business_list.[N].language
    string    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  data.[N].role_business_list.[N].prompt
    string    提示词。
  data.[N].role_business_list.[N].knowledge_library_list.[N].knowledge_type
    string    知识库类型
    * QUESTION_ANSWER：问答
    * DOCUMENT：文档
  data.[N].role_business_list.[N].knowledge_library_list.[N].knowledge_library_info_list.[N].knowledge_library_id
    string    知识库ID。
  data.[N].role_business_list.[N].knowledge_library_list.[N].knowledge_library_info_list.[N].name
    string    知识库名称。
  data.[N].role_business_list.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].role_business_list.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].llm_source
    string    使用的大语言模型来源
    * LLM_CONFIG：大语言模型配置
    * DEEP_SEEK：内置的DEEPSEEK
  data.[N].llm_config_id
    string    大语言模型配置ID。
  data.[N].plugin_config_list.[N].plugin_type
    string    插件类型
    * WEATHER_QUERY：天气查询
    * WEB_SEARCH：网络搜索
  data.[N].plugin_config_list.[N].plugin_source
    string    使用的插件来源
    * PLUGIN_CONFIG：插件配置
    * DEFAULT：默认
  data.[N].plugin_config_list.[N].plugin_config_id
    string    插件配置ID。
  data.[N].mcp_server_info_list.[N].mcp_server_id
    string    MCP服务端对接配置ID。
  data.[N].mcp_server_info_list.[N].name
    string    MCP服务端对接配置名称。
  data.[N].instruction_library_id
    string    指令集ID。
  data.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "create_time": "2023-09-01T06:34:21Z",
      "description": "我是展厅接待",
      "llm_config_id": "87f7c101f727403fb018987603a3802b",
      "llm_source": "LLM_CONFIG",
      "name": "展厅接待",
      "plugin_config_list": [
        {
          "plugin_config_id": "87f7c101f727403fb018987603a3802b",
          "plugin_source": "PLUGIN_CONFIG",
          "plugin_type": "WEATHER_QUERY"
        }
      ],
      "role_business_list": [
        {
          "knowledge_library_list": [
            {
              "knowledge_library_info_list": [
                {
                  "knowledge_library_id": "2c9f0081938721d801938723cd2d0001",
                  "name": "问答库"
                }
              ],
              "knowledge_type": "QUESTION_ANSWER"
            }
          ],
          "language": "CN",
          "prompt": "请扮演一名展厅接待"
        }
      ],
      "role_id": "b3e2b1db10b34f45bff241b133142627",
      "update_time": "2023-09-01T06:34:21Z"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
