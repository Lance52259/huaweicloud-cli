# ResetActiveCode

该接口用于重置激活码。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-human-chat/active-code/{{active_code_id}}/reset`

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
  --active_code_id
    required    string    path    激活码ID。
  --clean_auth_credential
    optional    boolean    body    是否清除鉴权凭证。
```

## 请求示例

1. 执行 `hcloud MetaStudio ResetActiveCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ResetActiveCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "clean_auth_credential": true
  },
  "path": {
    "active_code_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ResetActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  active_code_id
    string    激活码ID。
  active_code
    string    激活码。
  robot_id
    string    应用ID。
  room_id
    string    智能交互对话ID。
  valid_period
    integer    有效天数（0表示长期有效）。
  expire_time
    string    过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_code": "K93SY62U3",
  "active_code_id": "39b9cedccec1f19b33d8f7ce1a6d35b8",
  "create_time": "2023-09-01T06:34:21Z",
  "expire_time": "2023-09-04T06:50:21Z",
  "robot_id": "4d54xxxxxxc446249xxxxxxxxxx6526",
  "room_id": "41c86xxxxxx34253850af102cdxxxxxx",
  "update_time": "2023-09-01T06:50:21Z",
  "valid_period": 3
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
