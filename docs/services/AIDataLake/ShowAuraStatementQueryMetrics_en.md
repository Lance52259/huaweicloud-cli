# ShowAuraStatementQueryMetrics

Query statement monitoring details.
Enter workspace_id, session_id, statement_ID, outputs SQL monitoring data for this session.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/query-metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --session_id
    required    string    path    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --statement_id
    required    string    path    **Parameter Description**: statement id.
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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
