# ShowAuraStatementQueryMetrics

Query statement monitoring details.
Enter workspace_id，session_id，statement_ID, outputs SQL monitoring data for this session.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/query-metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --session_id
    required    string    path    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --statement_id
    required    string    path    **Parameter Description**: statement id。
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, underscores.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowAuraStatementQueryMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].session_id
    string    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  [N].statement_id
    string    **Parameter Description**: Statement ID.
    **Value Range**: N/A.
  [N].start_time
    string    **Parameter Description**: Statement start time.
    **Value Range**: N/A.
  [N].duration
    integer    **Parameter Description**: Statement execution duration (unit: ms).
    **Value Range**: N/A.
  [N].schema_name
    string    **Parameter Description**: Schema name during statement execution.
    **Value Range**: N/A.
  [N].query
    string    **Parameter Description**: Query statement.
    **Value Range**: N/A.
  [N].query_plan
    string    **Parameter Description**: Statement plan information.
    **Value Range**: N/A.
  [N].estimate_total_time
    integer    **Parameter Description**: Estimated statement execution duration (unit: ms).
    **Value Range**: N/A.
  [N].estimate_left_time
    integer    **Parameter Description**: Estimated remaining statement duration (unit: ms).
    **Value Range**: N/A.
  [N].startup_coordinator_duration
    integer    **Parameter Description**: CN startup duration (unit: ms).
    **Value Range**: N/A.
  [N].create_session_duration
    integer    **Parameter Description**: Session creation duration (unit: ms).
    **Value Range**: N/A.
  [N].enqueue_statement_duration
    integer    **Parameter Description**: Duration of statement joining task queue (unit: ms).
    **Value Range**: N/A.
  [N].queue_duration
    integer    **Parameter Description**: Statement queue duration (unit: ms).
    **Value Range**: N/A.
  [N].write_resultset_duration
    integer    **Parameter Description**: Statement result set write duration (unit: ms).
    **Value Range**: N/A.
  [N].parse_time
    integer    **Parameter Description**: Pre-execution parsing time (unit: ms).
    **Value Range**: N/A.
  [N].estimate_memory
    integer    **Parameter Description**: Estimated memory usage (unit: MB).
    **Value Range**: N/A.
  [N].status
    string    **Parameter Description**: Statement status, WLM status.
    **Value Range**: N/A.
  [N].error_info
    string    **Parameter Description**: Statement error information.
    **Value Range**: N/A.
  [N].dn_time_skew_percent
    integer    **Parameter Description**: DN duration skew percentage (unit:%）。
    **Value Range**: N/A.
  [N].dn_max_peak_memory
    integer    **Parameter Description**: DN maximum peak memory (unit: MB).
    **Value Range**: N/A.
  [N].dn_average_peak_memory
    integer    **Parameter Description**: DN average peak memory (unit: MB).
    **Value Range**: N/A.
  [N].dn_spill_skew_percent
    integer    **Parameter Description**: DN spill skew rate (unit:%）。
    **Value Range**: N/A.
  [N].dn_write_disk_total_size
    integer    **Parameter Description**: DN total spill size (unit: MB).
    **Value Range**: N/A.
  [N].dn_spill_obs_total_size
    integer    **Parameter Description**: DN total OBS spill size (unit: MB).
    **Value Range**: N/A.
  [N].cn_spill_obs_size
    integer    **Parameter Description**: CN OBS spill size (unit: MB).
    **Value Range**: N/A.
  [N].disk_cache_hit_ratio
    number    **Parameter Description**: Disk cache hit rate.
    **Value Range**: N/A.
  [N].obs_io_req_avg_latency
    integer    **Parameter Description**: OBS IO request average latency (unit: us).
    **Value Range**: N/A.
  [N].obs_io_req_latency_gt_1s
    integer    **Parameter Description**: OBS Count of IO request latency greater than 1 second.
    **Value Range**: N/A.
  [N].obs_io_req_latency_gt_10s
    integer    **Parameter Description**: OBS Count of IO request latency greater than 10 seconds.
    **Value Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "cn_spill_obs_size": 0,
    "create_session_duration": 12,
    "disk_cache_hit_ratio": 0,
    "dn_average_peak_memory": 0,
    "dn_max_peak_memory": 0,
    "dn_spill_obs_total_size": 0,
    "dn_spill_skew_percent": 0,
    "dn_time_skew_percent": 0,
    "dn_write_disk_total_size": 0,
    "duration": 30168,
    "enqueue_statement_duration": 0,
    "error_info": "",
    "estimate_memory": 4096,
    "obs_io_req_avg_latency": 0,
    "obs_io_req_latency_gt_10s": 0,
    "obs_io_req_latency_gt_1s": 0,
    "parse_time": 76,
    "query": "SELECT write_to_file1212('/work_dir/actor_share/019ebf09-9043-7712-b2f5-457c448921da/1234.txt','***') WITH ARGUMENTS(cpu=0.33, memory=128);",
    "query_plan": "",
    "queue_duration": 0,
    "schema_name": "default_db",
    "session_id": "019ebf09-9043-7712-b2f5-457c448921da",
    "start_time": "2026-06-13T03:32:39.386Z",
    "startup_coordinator_duration": 531,
    "statement_id": "019ebf09-ed4d-7cfe-a577-c752b9a9962c",
    "status": "SUCCESSFUL",
    "write_resultset_duration": 0
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
