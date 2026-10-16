# ShowInstanceInfos

查询表相关的作业算子运行实例信息，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/node/{{task_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --task_id
    required    string    path    作业算子id
  --end_time
    required    number    query    搜索参数时间范围的结束时间,例：1705311669796
  --job_name
    required    string    query    作业算子名称
  --limit
    required    integer    query    分页参每页数量
  --offset
    required    integer    query    分页参数偏移量
  --start_time
    required    number    query    搜索参数时间范围的开始时间，例：1705248000000
  --workspace_id
    optional    string    query    空间id
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowInstanceInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowInstanceInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "end_time": 1,
    "job_name": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowInstanceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status_code
    integer    响应码
  body
    string    响应体
  header_map
    object    响应头，结构为Map<String,String>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": "{\n\t\"msg\":\"success\",\n\t\"rows\":[\n\t\t{\n\t\t\t\"endTime\":0,\n\t\t\t\"executionLogPath\":\"obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/b88c445407b24283aa949f9833a38fd8/etl-dli2dws/2024-01-11_09_01_39.684/ETL_Job_dli2dws/ETL_Job_dli2dws.job\",\n\t\t\t\"failCount\":-1,\n\t\t\t\"forceSuccess\":0,\n\t\t\t\"inputRowCount\":-1,\n\t\t\t\"jobId\":1,\n\t\t\t\"jobName\":\"ETL_Job_dli2dws\",\n\t\t\t\"outputRowCount\":-1,\n\t\t\t\"owner\":\"username\",\n\t\t\t\"planTime\":1704934907000,\n\t\t\t\"retryTimes\":0,\n\t\t\t\"runningData\":\"{\\\"obsDataPath\\\":\\\"obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/1e490376-4778-3a55-a2f5-76b4ac707a87/20240111090152_YqBe/obsData/\\\",\\\"jobId\\\":\\\"ca7ec295-0fe7-4fe9-bb2e-30f946334b28\\\",\\\"dliCurrentStep\\\":\\\"1\\\",\\\"firstTimeEtlSqlList\\\":\\\"Create table if NOT EXISTS wk.wk_shuju_temp_20240111090152_RVo0 (\\\\n  num int,\\\\n  sno string,\\\\n  name string\\\\n) using csv options(\\\\n  path 'obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/1e490376-4778-3a55-a2f5-76b4ac707a87/20240111090152_YqBe/obsData/',mode 'DROPMALFORMED'\\\\n);\\\\nINSERT into TABLE wk.wk_shuju_temp_20240111090152_RVo0\\\\n  select\\\\n      num,\\\\n      sno,\\\\n      name\\\\n  from wk.wk_shuju   ;\\\\ndrop table if exists wk.wk_shuju_temp_20240111090152_RVo0;\\\",\\\"type\\\":\\\"DLI\\\"}\",\n\t\t\t\"runningParam\":\"{\\\"total\\\":1,\\\"rows\\\":[{\\\"name\\\":\\\"运行参数\\\",\\\"value\\\":\\\"com.hwclouds.dataide.lts.plugins.hwclouds.etl.ETLJobRunner;dps;dps\\\"}]}\",\n\t\t\t\"runningTime\":0,\n\t\t\t\"speed\":0.0,\n\t\t\t\"startTime\":1704934916000,\n\t\t\t\"status\":\"running\",\n\t\t\t\"submitTime\":1704934907691,\n\t\t\t\"taskId\":937987,\n\t\t\t\"taskName\":\"etl-dli2dws\",\n\t\t\t\"taskRunningLogId\":126074594,\n\t\t\t\"type\":\"ETLJob\",\n\t\t\t\"workspaceId\":\"b88c445407b24283aa949f9833a38fd8\",\n\t\t\t\"workspaceName\":\"kw_test\"\n\t\t}\n\t],\n\t\"success\":true,\n\t\"total\":1\n}",
  "header_map": {
    "Cache-Control": "no-cache, no-store, must-revalidate",
    "Connection": "keep-alive",
    "Content-Length": "1692",
    "Content-Type": "application/json;charset=UTF-8",
    "Date": "Thu, 11 Jan 2024 01:29:22 GMT",
    "Expires": "Thu, 01 Jan 1970 00:00:00 GMT",
    "Keep-Alive": "timeout=20",
    "Pragma": "no-cache",
    "Server": "CloudMiddleWareTomcat",
    "X-Content-Type-Options": "nosniff",
    "X-Frame-Options": "SAMEORIGIN",
    "X-Request-Id": "e8c092e7-2acf-4f26-ab84-80f296352d99-1704936562490-scheduler03",
    "X-XSS-Protection": "1; mode=block"
  },
  "status_code": 200
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
