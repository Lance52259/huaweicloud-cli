# BatchResetInstance

实例批量重置，
调用此api的前提条件是租户需要先购买koophone云手机实例。
调用该接口后，当前实例会被初始化。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/batch-reset`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_ids.[N]
    required    array<string>    body    实例列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooPhone BatchResetInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone BatchResetInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooPhone BatchResetInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.cmd_jobs.[N].instance_id
    string    实例列表
  data.cmd_jobs.[N].job_id
    string    异步命令任务id
  data.task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "cmd_jobs": [
        {
          "instance_id": "XvH39QVW",
          "job_id": "L0XM9bL0sFoKJo-6BEjFzN6ut2jsoH_1"
        },
        {
          "instance_id": "Vpp8rC4Y",
          "job_id": "1564567b8bab40f34711234cb80d0123"
        }
      ],
      "task_id": "ZGCAorI8ocwK7U7_t0AfH26P-DjwDw8Yknf4"
    }
  },
  "error_code": "0",
  "error_msg": "ok"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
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
