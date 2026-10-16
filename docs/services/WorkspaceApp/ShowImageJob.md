# ShowImageJob

该接口用于查询异步任务的执行情况，比如查询创建镜像实例任务的执行状态。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/image-server-jobs/{{job_id}}`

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
hcloud WorkspaceApp ShowImageJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID。
  job_type
    string    job类型。
    * `CREATE_SERVER` - 创建镜像实例
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `DELETE_SERVER` - 删除镜像实例
  begin_time
    string    任务创建时间。
  end_time
    string    任务结束时间。
  status
    string    job状态。
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS - 完成
    * `FAILED` - 失败
  sub_jobs_total
    integer    子任务总数。
  sub_jobs.[N].id
    string    子任务ID。
  sub_jobs.[N].job_type
    string    job类型。
    * `CREATE_SERVER` - 创建镜像实例
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `DELETE_SERVER` - 删除镜像实例
  sub_jobs.[N].job_resource_info.resource_id
    string    资源ID。
  sub_jobs.[N].job_resource_info.resource_name
    string    产物名称，或者被操作资源名称。
  sub_jobs.[N].begin_time
    string    任务创建时间。
  sub_jobs.[N].end_time
    string    任务结束时间。
  sub_jobs.[N].status
    string    job详情的状态
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 终止中
  sub_jobs.[N].job_execute_info.error_code
    string    任务执行失败时的错误码。
  sub_jobs.[N].job_execute_info.error_message
    string    任务失败原因。
  sub_jobs.[N].project_id
    string    项目ID。
  sub_jobs.[N].job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2024-05-20T10:39:49.61Z",
  "end_time": "2024-05-20T11:03:24.206Z",
  "id": "702364883651395584",
  "job_type": "CREATE_SERVER_IMAGE",
  "status": "SUCCESS",
  "sub_jobs": [
    {
      "begin_time": "2024-05-20T10:39:50.723Z",
      "end_time": "2024-05-20T11:03:24.194Z",
      "id": "702364884037271552",
      "job_execute_info": {
        "error_code": "",
        "error_message": ""
      },
      "job_id": "702364883651395584",
      "job_resource_info": {
        "resource_id": "f5d443de-a623-4950-a74d-569fe63c1f7a",
        "resource_name": "123"
      },
      "job_type": "CREATE_SERVER_IMAGE",
      "project_id": "a4da8115c9d8464ead3a38309130523f",
      "status": "SUCCESS"
    }
  ],
  "sub_jobs_total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
