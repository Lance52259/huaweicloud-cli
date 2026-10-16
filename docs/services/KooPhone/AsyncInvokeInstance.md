# AsyncInvokeInstance

实例执行异步命令接口。
调用此api的前提条件是租户需要先购买koophone云手机实例。
可以通过调用该接口实现对自己的koophone云手机实例进行异步adb指令操作。
调用完该接口后携带该接口返回的task_id去调用实例执行任务查询接口。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/async-command`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --command
    required    string    body    命令，最大长度为1024字节，只支持大小写字母、数字、下划线（_）、点（.）、斜线（/）、冒号（:）、中划线（-）。
  --instance_ids.[N]
    required    array<string>    body    实例列表
```

## 请求示例

1. 执行 `hcloud KooPhone AsyncInvokeInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone AsyncInvokeInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "instance_ids": [
      {}
    ]
  }
}
```

```bash
hcloud KooPhone AsyncInvokeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码，错误码规范KooPhone.API.1001，数字递增
  error_msg
    string    响应描述
  data.task_id
    string    任务id
  data.cmd_jobs.[N].instance_id
    string    实例列表
  data.cmd_jobs.[N].job_id
    string    异步命令任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "cmd_jobs": [
      {
        "instance_id": "a44uhlf7",
        "job_id": "1564567b8bab40f34711234cb80d0123"
      },
      {
        "instance_id": "efjy72gs",
        "job_id": "1564567b8bab40f34711234cb80d0456"
      }
    ],
    "task_id": "6837531fd3f54550927b930180a706bf"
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
