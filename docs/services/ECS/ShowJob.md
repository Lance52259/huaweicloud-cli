# ShowJob

查询Job的执行状态。

对于创建云服务器、删除云服务器、云服务器批量操作和网卡操作等异步API，命令下发后，会返回job_id，通过job_id可以查询任务的执行状态。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    异步请求的任务ID。
```

## 请求示例

```bash
hcloud ECS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  begin_time
    string    开始时间。
  code
    string    查询Job的API请求出现错误时，返回的错误码。
  end_time
    string    结束时间。
  entities.server_id
    string    云服务器相关操作显示server_id。
  entities.nic_id
    string    网卡相关操作显示nic_id。
  entities.sub_jobs.[N].status
    string    Job的状态。
    
    - SUCCESS：成功。
    
    - RUNNING：运行中。
    
    - FAIL：失败。
    
    - INIT：正在初始化。
  entities.sub_jobs.[N].entities.server_id
    string    云服务器相关操作显示server_id。
  entities.sub_jobs.[N].entities.nic_id
    string    网卡相关操作显示nic_id。
  entities.sub_jobs.[N].entities.errorcode_message
    string    子任务执行失败的具体原因。
  entities.sub_jobs.[N].job_id
    string    子任务的ID。
  entities.sub_jobs.[N].job_type
    string    子任务的类型。
  entities.sub_jobs.[N].begin_time
    string    开始时间。
  entities.sub_jobs.[N].end_time
    string    结束时间。
  entities.sub_jobs.[N].error_code
    string    Job执行失败时的错误码。
    
    Job执行成功后，该值为null。
  entities.sub_jobs.[N].fail_reason
    string    Job执行失败时的错误原因。
    
    Job执行成功后，该值为null。
  entities.sub_jobs_total
    integer    子任务数量。
  error_code
    string    Job执行失败时的错误码。
    
    Job执行成功后，该值为null。
  fail_reason
    string    Job执行失败时的错误原因。
    
    Job执行成功后，该值为null。
  job_id
    string    异步请求的任务ID。
  job_type
    string    异步请求的任务类型。
  message
    string    查询Job的API请求出现错误时，返回的错误消息。
  status
    string    Job的状态。
    
    - SUCCESS：成功。
    
    - RUNNING：运行中。
    
    - FAIL：失败。
    
    - INIT：正在初始化。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2016-04-25T20:04:34.604Z",
  "end_time": "2016-04-25T20:08:41.593Z",
  "entities": {
    "sub_jobs": [
      {
        "begin_time": "2016-04-25T20:04:47.591Z",
        "end_time": "2016-04-25T20:08:21.328Z",
        "entities": {
          "server_id": "bae51750-0089-41a1-9b18-5c777978ff6d"
        },
        "error_code": null,
        "fail_reason": null,
        "job_id": "2c9eb2c5544cbf6101544f0635672b60",
        "job_type": "createSingleServer",
        "status": "SUCCESS"
      }
    ],
    "sub_jobs_total": 1
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "2c9eb2c5544cbf6101544f0602af2b4f",
  "job_type": "createServer",
  "status": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
