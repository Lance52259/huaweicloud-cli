# CreateRole

该接口用于创建角色。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/role`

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

1. 执行 `hcloud MetaStudio CreateRole --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateRole --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "instruction_library_id": "value",
    "llm_config_id": "value",
    "llm_source": "value",
    "mcp_server_id_list": [
      {}
    ],
    "name": "value",
    "plugin_config_list": [
      {
        "plugin_config_id": "value",
        "plugin_source": "value",
        "plugin_type": "value"
      }
    ],
    "role_business_list": [
      {
        "knowledge_library_list": [
          {
            "knowledge_library_id_list": [
              {}
            ],
            "knowledge_type": "value"
          }
        ],
        "language": "value",
        "prompt": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateRole --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
