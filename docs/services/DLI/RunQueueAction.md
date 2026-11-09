# RunQueueAction

该功能用于重新启动队列、扩容队列、缩容队列。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/queues/{{queue_name}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    -
  --action
    required    string    body    执行动作：restart：重启scale_out：扩容scale_in：缩容，目前只支持restart、scale_out、scale_in。
  --cu_count
    optional    integer    body    队列的实际CU。
  --force
    optional    boolean    body    是否强制重启，action为restart时可选择配置，默认为false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI RunQueueAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RunQueueAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "restart",
    "cu_count": 0,
    "force": true
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI RunQueueAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  job_id
    string    当force为true的时候返回的jobId，可以根据job_id的状态来看最终结果
  message
    string    系统提示信息，执行成功时，信息可能为空。
  queue_name
    string    扩缩容的队列名称。
  result
    boolean    扩缩容结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "Restart success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0008",
  "error_msg": "There is no queue named test"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DLI.0015",
  "error_msg": "Token info for token is null, return."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
