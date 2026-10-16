# RegisterAuthorizedQueue

该API用于与其他用户共享指定的队列，可以给用户赋使用指定的队列的权限或者收回使用权限。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/queues/user-authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI RegisterAuthorizedQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RegisterAuthorizedQueue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "privileges": [
      {}
    ],
    "queue_name": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RegisterAuthorizedQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
