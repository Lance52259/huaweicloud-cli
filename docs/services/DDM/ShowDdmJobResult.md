# ShowDdmJobResult

获取指定ID的任务信息

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DDM ShowDdmJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.id
    string    任务ID。
  job.name
    string    任务名称。
  job.status
    string    任务执行状态。
    
    取值：
    值为“Running”，表示任务正在执行。
    值为“Completed”，表示任务执行成功。
    值为“Failed”，表示任务执行失败。
  job.created_time
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  job.end_time
    string    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  job.process
    string    任务执行进度。
    
    执行中状态才返回执行进度，例如“60%”，表示任务执行进度为60%，否则返回“”。
  job.instance.id
    string    实例ID。
  job.instance.name
    string    实例名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "created_time": "2018-08-06T10:41:14+0000",
    "end_time": "2018-08-06T16:41:14+0000",
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin09",
      "name": "DDM-test"
    },
    "name": "CreateInstance",
    "process": "60%",
    "status": "Running"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
