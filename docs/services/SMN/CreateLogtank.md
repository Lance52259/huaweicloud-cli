# CreateLogtank

为指定Topic绑定一个云日志，用于记录主题消息发送状态等信息。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --log_group_id
    required    string    body    云日志服务日志组ID。
  --log_stream_id
    required    string    body    云日志服务日志流ID。
```

## 请求示例

```bash
hcloud SMN CreateLogtank --cli-profile=profileName --project_id=value --topic_urn=value --log_group_id=value --log_stream_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识。
  id
    string    云日志信息唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
  "request_id": "42f3b0cd1c894e87aa0275ce33305b21"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": "SMN.0167",
  "details": {
    "error_code": "string",
    "error_msg": "string"
  },
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "message": "xxxxxxxx",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
