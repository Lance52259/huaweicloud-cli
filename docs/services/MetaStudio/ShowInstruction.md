# ShowInstruction

该接口用于查询指令详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/wise-brain-manager/instruction/{{instruction_id}}`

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
  --instruction_id
    required    string    path    指令ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowInstruction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowInstruction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instruction_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowInstruction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instruction_id
    string    指令ID。
  name
    string    指令名称。
  description
    string    指令描述。
  instruction
    string    操作指令。
  slot_list.[N].name
    string    槽位名称。
  slot_list.[N].description
    string    槽位描述。
  slot_list.[N].knowledge_library_list.[N].language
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
  slot_list.[N].knowledge_library_list.[N].knowledge_library_id
    string    知识库ID。
  reply_words_list.[N].language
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
  reply_words_list.[N].reply_words
    string    回复话术，多个回复话术间用换行符\n分隔。
  create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-09-01T06:34:21Z",
  "description": "IPTV指令，用于播放电视对应频道的节目",
  "instruction": "{\"type\":20,\"instruct\":\"CHANNEL\",\"channelName\":\"{channelName}\"}",
  "instruction_id": "ea2934bd5354442d80b4df11a52bbfe9",
  "name": "看电视",
  "reply_words_list": [
    {
      "language": "CN",
      "reply_words": "已为您打开。\\n已操作完成。"
    }
  ],
  "slot_list": [
    {
      "description": "频道名称",
      "knowledge_library_list": [
        {
          "knowledge_library_id": "8a2de18a95ac6b280195ac6b84ad0000",
          "language": "CN"
        }
      ],
      "name": "channelName"
    }
  ],
  "update_time": "2023-09-01T06:34:21Z"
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
