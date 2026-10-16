# CancelInstance

调用此api的前提条件是租户需要先购买koophone云手机实例。
将云机取消分配给租户指定的用户，调用后会清除用户云机使用数据。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/unassign`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_instances.[N].instance_id
    required    string    body    实例id
  --user_instances.[N].user_id
    required    string    body    用户id
```

## 请求示例

```bash
hcloud KooPhone CancelInstance --cli-profile=profileName --user_instances.[N].instance_id=value --user_instances.[N].user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    "cmd_jobs": [
      {
        "instance_id": "string",
        "job_id": "string"
      }
    ],
    "task_id": "string"
  },
  "error_code": "string",
  "error_msg": "string"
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
