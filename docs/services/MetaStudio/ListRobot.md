# ListRobot

该接口用于查询应用列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-chat/robot`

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
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --robot_type
    optional    string    query    交互对接类型
     * LIVE:直播交互
     * CHAT:智能交互
  --room_id
    optional    string    query    智能交互对话房间ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListRobot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListRobot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "robot_type": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud MetaStudio ListRobot --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].robot_id
    string    应用ID。
  data.[N].name
    string    应用名称。
  data.[N].room_id
    string    智能交互对话房间ID。
  data.[N].app_id
    string    第三方应用ID。
  data.[N].app_type
    integer    对接第三方应用厂商类型。
    > 0：科大讯飞AIUI；1：华为云CBS；2：科大讯飞星火交互认知大模型；5：第三方驱动；6：第三方语言模型；7：交互助手；8：奇妙问
  data.[N].app_key
    string    应用的AccessKey或帐号。
  data.[N].robot_type
    string    交互对接类型
    * LIVE:直播交互
    * CHAT:智能交互
  data.[N].language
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
  data.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].region
    integer    CBS所在区域
  data.[N].cbs_project_id
    string    CBS所在区域的projectId
  data.[N].llm_url
    string    第三方语言模型地址。
  data.[N].is_stream
    boolean    是否采用流式响应。
  data.[N].chat_rounds
    integer    支持的多轮对话数量，取值大于1时，请求第三方语言模型时将携带历史对话信息。
  data.[N].is_ifly_production
    boolean    是否为正式环境
  data.[N].tail_silence_time
    integer    语音识别后端点静音时长默认500ms
  data.[N].role_id
    string    奇妙问角色ID。
  data.[N].sis_region
    integer    SIS所在区域
  data.[N].sis_project_id
    string    SIS所在区域的projectId
  data.[N].enable_hot_words
    boolean    是否开启热词
  data.[N].enable_question_audit
    boolean    是否开启提问文本审核开关
  data.[N].asr_type
    string    对接的ASR厂商类型
    * EI_SIS:华为云SIS（仅国内站点支持）
    * MOBVOI:出门问问（仅海外站点支持）
  data.[N].asr_account
    string    ASR帐号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "app_id": "e1xxxecf",
      "app_type": 0,
      "create_time": "2023-09-01T06:34:21Z",
      "enable_hot_words": false,
      "enable_question_audit": true,
      "language": "CN",
      "name": "展厅机器人",
      "robot_id": "b3e2b1db10b34f45bff241b133142627",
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
