# CreateEvent

create an event

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/management/event`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --component
    required    string    body    the component of the codearts snap
  --data
    optional    object    body    the data of the event
  --object
    optional    string    body    the the object of the verb
  --verb
    optional    string    body    the verb of the action
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component": "codebot",
    "data": "{}",
    "object": "/api/path",
    "verb": "access"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_id
    integer    the id of event
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event_id": 234
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
