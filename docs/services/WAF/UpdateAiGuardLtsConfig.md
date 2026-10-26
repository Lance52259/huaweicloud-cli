# UpdateAiGuardLtsConfig

配置或更新租户的 LTS 日志转发设置，包括日志组、日志流 ID 及开关状态。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/aiguard/config/lts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enabled
    optional    boolean    body    开关状态（true：开启，false：关闭）
  --lts_id_info.lts_access_stream_id
    optional    string    body    LTS 日志流 ID
  --lts_id_info.lts_group_id
    optional    string    body    LTS 日志组 ID
```

## 请求示例

```bash
hcloud WAF UpdateAiGuardLtsConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    开关状态（true：开启，false：关闭）
  lts_id_info.lts_access_stream_id
    string    LTS 日志流 ID
  lts_id_info.lts_group_id
    string    LTS 日志组 ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "lts_id_info": {
    "lts_access_stream_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee875305",
    "lts_group_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee875305"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
