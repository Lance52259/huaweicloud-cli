# CreateRole

该接口用于创建角色。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/role`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --description
    required    string    body    角色描述。
  --llm_source
    required    string    body    使用的大语言模型来源
    * LLM_CONFIG：大语言模型配置
    * DEEP_SEEK：内置的DEEPSEEK
  --name
    required    string    body    角色名称。
  --role_business_list.[N].language
    required    string    body    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  --instruction_library_id
    optional    string    body    指令集ID。
  --llm_config_id
    optional    string    body    大语言模型配置ID。
  --mcp_server_id_list.[N]
    optional    array<string>    body    MCP服务端对接配置ID列表
  --plugin_config_list.[N].plugin_config_id
    optional    string    body    插件配置ID。
  --plugin_config_list.[N].plugin_source
    optional    string    body    使用的插件来源
    * PLUGIN_CONFIG：插件配置
    * DEFAULT：默认
  --plugin_config_list.[N].plugin_type
    optional    string    body    插件类型
    * WEATHER_QUERY：天气查询
    * WEB_SEARCH：网络搜索
  --role_business_list.[N].knowledge_library_list.[N].knowledge_library_id_list.[N]
    optional    array<string>    body    知识库ID列表
  --role_business_list.[N].knowledge_library_list.[N].knowledge_type
    optional    string    body    知识库类型
    * QUESTION_ANSWER：问答
    * DOCUMENT：文档
  --role_business_list.[N].prompt
    optional    string    body    提示词。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateRole --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateRole --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "我是展厅接待",
    "instruction_library_id": "80ac485c5fa545a79f741df0aacf739a",
    "llm_config_id": "87f7c101f727403fb018987603a3802b",
    "llm_source": "LLM_CONFIG",
    "mcp_server_id_list": [
      {}
    ],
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
            "knowledge_library_id_list": [
              {}
            ],
            "knowledge_type": "QUESTION_ANSWER"
          }
        ],
        "language": "zh_CN",
        "prompt": "请扮演一名展厅接待"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateRole --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  role_id
    string    角色ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "role_id": "b3e2b1db10b34f45bff241b133142627"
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
