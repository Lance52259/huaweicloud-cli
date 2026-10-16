# ExecuteJob

实例执行任务批量查询。
调用此api的前提条件是租户需要先购买koophone云手机实例。
该接口需要和实例执行异步命令接口一起使用，使用实例执行异步命令接口返回的task_id作为路径上的参数以此获取异步命令执行的结果。
同时，该接口也可以和实例安装app接口一起使用，使用实例安装app接口返回的task_id作为路径上的参数，以此获取实例安装app的执行结果。
实例安装app接口返回的task_id有固定前缀“ZGCA”或者“FULFILL”,和实例执行异步命令接口返回的task_id有所区分。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`GET /v1/instances/tasks/{{task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    异步请求返回的任务id
```

## 请求示例

```bash
hcloud KooPhone ExecuteJob --cli-profile=profileName --task_id=value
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
  data.jobs.[N].job_id
    string    任务唯一标识
  data.jobs.[N].status
    integer    任务状态。0：未执行，1：运行中，2：成功，3：失败，-1：表示失败。如果是查询实例执行异步命令接口的结果状态，则状态枚举值为1、2和-1。 如果是查询实例安装app接口的任务执行结果状态，则状态枚举值为0、1、2、3。
  data.jobs.[N].error_code
    string    任务错误码
  data.jobs.[N].error_msg
    string    任务错误码说明
  data.jobs.[N].execute_msg
    string    任务执行返回内容，最长1024字节。命令执行成功和失败均将命令的输出返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "jobs": [
      {
        "error_code": "CPS0005",
        "error_msg": "Phone not found.",
        "execute_msg": null,
        "job_id": "1564567b8bab40f34711234cb80d0123",
        "status": -1
      },
      {
        "error_code": "",
        "error_msg": "",
        "execute_msg": "xxxxxx",
        "job_id": "1564567b8bab40f34711234cb80d0456",
        "status": 2
      }
    ]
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
