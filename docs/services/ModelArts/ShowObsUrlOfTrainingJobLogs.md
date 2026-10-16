# ShowObsUrlOfTrainingJobLogs

查询训练作业指定任务的日志（OBS临时链接，有效期5分钟），可全量查看或直接下载。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/logs/url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    训练作业的任务名称。可从训练作业详情中的status.tasks字段中获取。
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
```

## 请求示例

```bash
hcloud ModelArts ShowObsUrlOfTrainingJobLogs --cli-profile=profileName --project_id=value --task_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  obs_url
    string    日志OBS临时链接（复制到浏览器可查看当前全量日志）。
  shards.object_urls.[N]
    array<string>    **参数解释**：日志分片的obs下载链接集。 **取值范围**：不涉及。
  shards.count
    integer    **参数解释**：本次请求返回的日志分片数。 **取值范围**：不涉及。
  shards.total
    integer    **参数解释**：本次请求命中的日志分片总数。 **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "obs_url": "http://10.155.101.248:20000/cnnorth4-test/xk/00chess_test/test11/logs/modelarts-job-0f2ccdbb-4f34-4d53-afb9-d526f3be8c68-ma-platform-init-worker-0-172.16.24.51-01909681.log?AWSAccessKeyId=xxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
