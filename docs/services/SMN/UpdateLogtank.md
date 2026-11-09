# UpdateLogtank

更新指定Topic绑定的云日志。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks/{{logtank_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --logtank_id
    required    string    path    云日志信息唯一的资源标识。可通过[查询云日志](ListLogtank.xml)获取该标识。
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --log_group_id
    required    string    body    云日志服务日志组ID。
  --log_stream_id
    required    string    body    云日志服务日志流ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMN UpdateLogtank --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN UpdateLogtank --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
    "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49"
  },
  "path": {
    "logtank_id": "value",
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN UpdateLogtank --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识。
  logtank.id
    string    云日志信息唯一的资源标识。
  logtank.log_group_id
    string    云日志服务日志组ID。
  logtank.log_stream_id
    string    云日志服务日志流ID。
  logtank.create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  logtank.update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logtank": {
    "create_time": "2022-10-10T09:00:00Z",
    "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
    "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
    "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
    "update_time": "2022-10-10T09:00:00Z"
  },
  "request_id": "761bd2658f92411b9b01ae13e7961b11"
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
