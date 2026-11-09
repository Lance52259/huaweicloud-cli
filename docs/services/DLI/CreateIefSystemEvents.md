# CreateIefSystemEvents

该API用于处理IEF系统事件上报

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/edgesrv/system-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data.event_type
    required    string    body    资源类型
  --data.name
    required    string    body    资源名称
  --data.operation
    required    string    body    资源的操作类型
  --data.timestamp
    required    integer    body    事件产生的时间戳
  --data.topic
    required    string    body    消息发送的Topic
  --data.attributes
    optional    string    body    资源的属性
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateIefSystemEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateIefSystemEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data": {
      "attributes": "string",
      "event_type": "string",
      "name": "string",
      "operation": "string",
      "timestamp": 0,
      "topic": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateIefSystemEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "IEF 系统事件处理成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.28208",
  "error_msg": "IEF系统事件处理失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
