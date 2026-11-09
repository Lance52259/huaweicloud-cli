# TagOpsTraceLabel

trace数据打标签

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/traces/{{trace_id}}/label`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --trace_id
    required    string    path    trace的id
  --label.{*}
    optional    string    body    标注的过滤条件
  --session_id
    optional    string    body    会话id
  --span_id
    optional    string    body    span的id
  --trace_type
    optional    string    body    trace类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts TagOpsTraceLabel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts TagOpsTraceLabel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "label": {
      "{*}": "value"
    },
    "session_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "span_id": "a4e5-08fdca69cc66",
    "trace_type": "root"
  },
  "path": {
    "trace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts TagOpsTraceLabel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
