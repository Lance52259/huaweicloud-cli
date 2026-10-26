# SyncChat

异步聊天请求
:param data: ChatRequestMessage
:return:

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/codebreezetsbot/devmind/tsbot/async-chat`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --chat_id
    required    string    body    chat id
  --message
    required    string    body    message
  --case
    optional    string    body    case
  --infer_end
    optional    boolean    body    infer end
  --meta_prompt.[N]
    optional    array<string>    body    prompt
  --need_preprocess
    optional    boolean    body    need or not
  --task_parameters
    optional    object    body    task parameters
  --user_id
    optional    string    body    user id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE SyncChat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE SyncChat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "case": "value",
    "chat_id": "value",
    "infer_end": true,
    "message": "value",
    "meta_prompt": [
      {}
    ],
    "need_preprocess": true,
    "task_parameters": "value",
    "user_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE SyncChat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_id
    string    result_id
  status
    string    status
  error_message
    string    error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_message": "error",
  "result_id": "12345",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
