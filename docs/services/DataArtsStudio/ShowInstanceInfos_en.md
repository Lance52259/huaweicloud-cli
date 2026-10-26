# ShowInstanceInfos

get instances by node

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/node/{{task_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --task_id
    required    string    path    Node Id
  --end_time
    required    number    query    endTime, like:1705311669796
  --job_name
    required    string    query    Node Name
  --limit
    required    integer    query    limit
  --offset
    required    integer    query    offset
  --start_time
    required    number    query    startTime, like:1705248000000
  --workspace_id
    optional    string    query    Workspace Id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowInstanceInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowInstanceInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowInstanceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status_code
    integer    status code
  body
    string    response body string
  header_map
    object    response header
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "body": "{\n\t\"msg\":\"success\",\n\t\"rows\":[\n\t\t{\n\t\t\t\"endTime\":0,\n\t\t\t\"executionLogPath\":\"obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/b88c445407b24283aa949f9833a38fd8/etl-dli2dws/2024-01-11_09_01_39.684/ETL_Job_dli2dws/ETL_Job_dli2dws.job\",\n\t\t\t\"failCount\":-1,\n\t\t\t\"forceSuccess\":0,\n\t\t\t\"inputRowCount\":-1,\n\t\t\t\"jobId\":1,\n\t\t\t\"jobName\":\"ETL_Job_dli2dws\",\n\t\t\t\"outputRowCount\":-1,\n\t\t\t\"owner\":\"username\",\n\t\t\t\"planTime\":1704934907000,\n\t\t\t\"retryTimes\":0,\n\t\t\t\"runningData\":\"{\\\"obsDataPath\\\":\\\"obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/1e490376-4778-3a55-a2f5-76b4ac707a87/20240111090152_YqBe/obsData/\\\",\\\"jobId\\\":\\\"ca7ec295-0fe7-4fe9-bb2e-30f946334b28\\\",\\\"dliCurrentStep\\\":\\\"1\\\",\\\"firstTimeEtlSqlList\\\":\\\"Create table if NOT EXISTS wk.wk_shuju_temp_20240111090152_RVo0 (\\\\n  num int,\\\\n  sno string,\\\\n  name string\\\\n) using csv options(\\\\n  path 'obs://dlf-log-0833a5737480d53b2f25c010dc1a7b88/1e490376-4778-3a55-a2f5-76b4ac707a87/20240111090152_YqBe/obsData/',mode 'DROPMALFORMED'\\\\n);\\\\nINSERT into TABLE wk.wk_shuju_temp_20240111090152_RVo0\\\\n  select\\\\n      num,\\\\n      sno,\\\\n      name\\\\n  from wk.wk_shuju   ;\\\\ndrop table if exists wk.wk_shuju_temp_20240111090152_RVo0;\\\",\\\"type\\\":\\\"DLI\\\"}\",\n\t\t\t\"runningParam\":\"{\\\"total\\\":1,\\\"rows\\\":[{\\\"name\\\":\\\"runparam\\\",\\\"value\\\":\\\"com.hwclouds.dataide.lts.plugins.hwclouds.etl.ETLJobRunner;dps;dps\\\"}]}\",\n\t\t\t\"runningTime\":0,\n\t\t\t\"speed\":0.0,\n\t\t\t\"startTime\":1704934916000,\n\t\t\t\"status\":\"running\",\n\t\t\t\"submitTime\":1704934907691,\n\t\t\t\"taskId\":937987,\n\t\t\t\"taskName\":\"etl-dli2dws\",\n\t\t\t\"taskRunningLogId\":126074594,\n\t\t\t\"type\":\"ETLJob\",\n\t\t\t\"workspaceId\":\"b88c445407b24283aa949f9833a38fd8\",\n\t\t\t\"workspaceName\":\"kw_test\"\n\t\t}\n\t],\n\t\"success\":true,\n\t\"total\":1\n}",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
