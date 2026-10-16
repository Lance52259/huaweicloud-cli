# ShowJob

查询Job的执行状态。
可用于查询创建云硬盘，扩容云硬盘，删除云硬盘等API的执行状态。

- 云服务：EVS（EVS）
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
    required    string    path    job ID。
```

## 请求示例

```bash
hcloud EVS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    job的状态。SUCCESS：成功。RUNNING：运行中。FAIL：失败。INIT：正在初始化。
  entities.volume_type
    string    云硬盘的类型。
  entities.size
    integer    云硬盘的容量，单位为GB。
  entities.volume_id
    string    云硬盘的ID。
  entities.name
    string    云硬盘的名称。
  entities.sub_jobs.[N].status
    string    子job的状态。SUCCESS：成功。RUNNING：运行中。FAIL：失败。INIT：正在初始化。
  entities.sub_jobs.[N].entities.volume_type
    string    云硬盘的类型。
  entities.sub_jobs.[N].entities.size
    integer    云硬盘的容量，单位为GB。
  entities.sub_jobs.[N].entities.volume_id
    string    云硬盘的ID。
  entities.sub_jobs.[N].entities.name
    string    云硬盘的名称。
  entities.sub_jobs.[N].job_id
    string    子job的ID。
  entities.sub_jobs.[N].job_type
    string    子job的类型。createVolume：创建单个云硬盘。batchCreateVolume：批量创建云硬盘。deleteVolume：删除单个云硬盘。extendVolume：扩容云硬盘。bulkDeleteVolume：批量删除云硬盘。deleteSingleVolume：批量删除时逐个删除单个云硬盘。retypeVolume：对云硬盘做硬盘类型变更。
  entities.sub_jobs.[N].begin_time
    string    开始时间。
  entities.sub_jobs.[N].end_time
    string    结束时间。
  entities.sub_jobs.[N].error_code
    string    子job执行失败时的错误码。
  entities.sub_jobs.[N].fail_reason
    string    子job执行失败时的错误原因。
  job_id
    string    job的ID。
  job_type
    string    job的类型。createVolume：创建单个云硬盘。batchCreateVolume：批量创建云硬盘。deleteVolume：删除单个云硬盘。extendVolume：扩容云硬盘。bulkDeleteVolume：批量删除云硬盘。deleteSingleVolume：批量删除时逐个删除单个云硬盘。retypeVolume：对云硬盘做硬盘类型变更。
  begin_time
    string    开始时间。
  end_time
    string    结束时间。
  error_code
    string    job执行失败时的错误码。
  fail_reason
    string    job执行失败时的错误原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2016-03-08T07:40:13.219Z",
  "end_time": "",
  "entities": {
    "volume_id": "bdf1bb37-f20f-4266-9a04-f43e0a127376"
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "4010a32d535527910153552b492c0002",
  "job_type": "createVolume",
  "status": "RUNNING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
