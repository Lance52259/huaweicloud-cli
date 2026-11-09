# HandleIncident

HandleIncident 处理事件单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v2/incidents/{{incident_id}}/actions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --incident_id
    required    string    path    事件单ID
  --action
    required    string    body    动作名称
  --task_id
    required    string    body    任务ID
  --params
    optional    object    body    动作信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC HandleIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC HandleIncident --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "confirm",
    "params": {
      "virtual_confirm_comment": "12123123",
      "virtual_confirm_result": true
    },
    "task_id": "来自task接口"
  },
  "path": {
    "incident_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC HandleIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
