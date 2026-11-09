# ShowSqlJobProgress

该API用于获取作业执行进度信息，如果作业正在执行，可以获取到子作业的信息，如果作业刚开始或者已经结束，不可以获取到子作业信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}/progress`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud DLI ShowSqlJobProgress --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  job_id
    string    作业ID。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  progress
    number    正在运行的子作业的进度或者整个作业进度，该值只能粗略的估算子作业进度，不表示作业的详细进度。有两方面的含义：
    （1）如果整个作业刚开始运行或者在提交中，则进度展示为0；如果作业运行结束，则进度展示为1。此时progress表示整个作业的运行进度，因为没有子作业在运行，sub_job_id不展示。
    （2）如果有子作业在运行中，则展示该子作业的运行进度，progress的计算方法为：子作业已经完成的task数除以子作业总的task数。此时progress表示子作业的运行进度，sub_job_id展示。
  status
    string    作业状态。
  sub_job_id
    integer    正在运行的子作业ID，如果作业还没开始运行或者运行结束，则子作业ID可能为空。
  sub_jobs.[N].completion_time
    string    子作业completion_time，对应开源spark JobData的completionTime。
  sub_jobs.[N].description
    string    子作业description，对应开源spark JobData的description。
  sub_jobs.[N].id
    integer    子作业ID，对应开源spark JobData的jobId。
  sub_jobs.[N].job_group
    string    对应DLI的作业ID，对应开源spark JobData的jobGroup。
  sub_jobs.[N].killed_tasks_summary.{*}
    integer    子作业killed_tasks_summary，对应开源spark JobData的killedTasksSummary。
  sub_jobs.[N].name
    string    子作业name，对应开源spark JobData的name。
  sub_jobs.[N].num_active_stages
    integer    子作业正在运行的stage个数，对应开源spark JobData的numActiveStages。
  sub_jobs.[N].num_active_tasks
    integer    子作业正在运行的task个数，对应开源spark JobData的numActiveTasks。
  sub_jobs.[N].num_completed_indices
    integer    子作业完成指数，对应开源spark JobData的numCompletedIndices。
  sub_jobs.[N].num_completed_stages
    integer    子作业已经完成的stage个数，对应开源spark JobData的numCompletedStages。
  sub_jobs.[N].num_completed_tasks
    integer    子作业已经完成的task个数，对应开源spark JobData的numCompletedTasks。
  sub_jobs.[N].num_failed_stages
    integer    子作业失败的stage个数，对应开源spark JobData的numFailedStages。
  sub_jobs.[N].num_failed_tasks
    integer    子作业跳失败的task个数，对应开源spark JobData的numFailedTasks。
  sub_jobs.[N].num_killed_tasks
    integer    子作业kill掉的task个数，对应开源spark JobData的numKilledTasks。
  sub_jobs.[N].num_skipped_stages
    integer    子作业跳过的stage个数，对应开源spark JobData的numSkippedStages。
  sub_jobs.[N].num_skipped_tasks
    integer    子作业跳过的task个数，对应开源spark JobData的numSkippedTasks。
  sub_jobs.[N].num_tasks
    integer    子作业task的个数，对应开源spark JobData的numTasks。
  sub_jobs.[N].stage_ids.[N]
    array<integer>    子作业stage_ids，对应开源spark JobData的stageIds。
  sub_jobs.[N].status
    string    子作业状态，对应开源spark JobData的status。
  sub_jobs.[N].submission_time
    string    子作业submission_time，对应开源spark JobData的submissionTime。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
  "message": "",
  "progress": 0,
  "status": "RUNNING",
  "sub_job_id": 0,
  "sub_jobs": [
    {
      "id": 0,
      "job_group": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
      "name": "runJob at FileFormatWriter.scala:266",
      "num_active_stages": 1,
      "num_active_tasks": 1,
      "num_completed_indices": 0,
      "num_completed_stages": 0,
      "num_completed_tasks": 0,
      "num_failed_stages": 0,
      "num_failed_tasks": 0,
      "num_killed_tasks": 0,
      "num_skipped_stages": 0,
      "num_skipped_tasks": 0,
      "num_tasks": 1,
      "stage_ids": [
        0
      ],
      "status": "RUNNING",
      "submission_time": "Mon Jul 27 17:24:03 CST 2020"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "The queue backend version is too old or the queue is busy."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
