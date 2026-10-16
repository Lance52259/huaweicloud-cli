# ShowJob

查询任务的执行状态。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务id。
```

## 请求示例

```bash
hcloud CPH ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  job_id
    string    任务的唯一标识。
  begin_time
    string    任务处理开始时间，时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  end_time
    string    任务处理结束时间，时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  status
    integer    任务状态。
    - 1： 运行中
    - 2： 成功
    - -1： 失败
  phone_id
    string    云手机的唯一标识，云手机相关任务包含此字段。
  server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  error_msg
    string    任务错误码说明。
  error_code
    string    任务错误码。
  execute_msg
    string    任务执行返回内容，最长1024个字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2019-04-26T07:00:00Z",
  "end_time": "2019-04-26T07:00:06Z",
  "error_code": null,
  "error_msg": null,
  "execute_msg": null,
  "job_id": "6837531fd3f54550927b930180a706bf",
  "phone_id": "9b28fbe50ded4060b8149a47e55dba82",
  "request_id": "2676a3b4f7df49c297c6775989806d32",
  "status": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
