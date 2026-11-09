# RegisterAuthorizedQueue

该API用于与其他用户共享指定的队列，可以给用户赋使用指定的队列的权限或者收回使用权限。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/queues/user-authorization`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    指定赋权或回收。值为：grant，revoke或update。当用户同时拥有grant和revoke权限的时候才有权限使用update操作。
    grant：赋权。
    revoke：回收权限。
    update：清空原来的所有权限，赋予本次提供的权限数组中的权限。
  --privileges.[N]
    required    array<string>    body    待赋权、回收或更新的权限列表。可操作的权限可以是以下三种权限中的一种或多种。
    SUBMIT_JOB：提交作业
    CANCEL_JOB ：取消作业
    DROP_QUEUE ：删除队列
    说明：
    若需更新的权限列表为空，则表示回收用户在该队列的所有权限。
  --queue_name
    required    string    body    队列名称。
  --user_name
    required    string    body    被赋权用户名称。给该用户赋使用队列的权限，回收其使用权限，或者更新其使用权限。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI RegisterAuthorizedQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RegisterAuthorizedQueue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "grant",
    "privileges": [
      {}
    ],
    "queue_name": "queue1",
    "user_name": "tenant1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI RegisterAuthorizedQueue --cli-profile=profileName --cli-jsonInput=request.json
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
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
