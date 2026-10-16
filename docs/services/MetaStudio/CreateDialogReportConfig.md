# CreateDialogReportConfig

该接口用于创建对话结果上报配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/dialog-report-config`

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
  --enable_dialog_report
    required    boolean    body    对话结果上报开关
  --obs_bucket_name
    required    string    body    **参数解释**：
    接收对话结果上报的obs桶名。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64
    **默认取值**：
    不涉及
  --obs_endpoint
    required    string    body    **参数解释**：
    接收对话结果上报的obs终端节点。
    **约束限制**：
    需要为obs合法终端节点。
    **取值范围**：
    字符长度1-64
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateDialogReportConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateDialogReportConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable_dialog_report": true,
    "obs_bucket_name": "value",
    "obs_endpoint": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateDialogReportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    租户ID。
  obs_bucket_name
    string    **参数解释**：
    接收对话结果上报的obs桶名。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64
    **默认取值**：
    不涉及
  obs_endpoint
    string    **参数解释**：
    接收对话结果上报的obs终端节点。
    **约束限制**：
    需要为obs合法终端节点。
    **取值范围**：
    字符长度1-64
    **默认取值**：
    不涉及
  enable_dialog_report
    boolean    对话结果上报开关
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
  "enable_dialog_report": true,
  "obs_bucket_name": "Intelligent_Interaction_chat_dialog",
  "obs_endpoint": "obs.cn-north-4.myhuaweicloud.com",
  "project_id": "70b76xxxxxx34253880af501cdxxxxxx",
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
