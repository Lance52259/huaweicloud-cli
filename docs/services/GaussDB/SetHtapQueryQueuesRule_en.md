# SetHtapQueryQueuesRule

This API is used to set thresholds for the current query queue.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/query-queue/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which is compliant with the UUID format.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --query_queue_rule.query_queue_concurrency_limit
    required    integer    body    **Definition**
    
    Max. queries that can be executed simultaneously.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  --query_queue_rule.query_queue_cpu_used_pct_limit
    required    integer    body    **Definition**
    
    CPU usage (%).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  --query_queue_rule.query_queue_max_queued_queries
    required    integer    body    **Definition**
    
    Max. queuing queries.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0 or a positive integer
    
    **Default Value**
    
    1024
  --query_queue_rule.query_queue_mem_used_pct_limit
    required    integer    body    **Definition**
    
    Memory usage (%).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  --query_queue_rule.query_queue_pending_timeout_second
    required    integer    body    **Definition**
    
    Max. queuing time (s).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0 or a positive integer
    
    **Default Value**
    
    300
  --query_queue_rule.enable_query_queue_select
    optional    string    body    **Definition**
    
    Whether the query queue is enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    
    false
```

## Examples

1. Run `hcloud GaussDB SetHtapQueryQueuesRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SetHtapQueryQueuesRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "query_queue_rule": {
      "enable_query_queue_select": "value",
      "query_queue_concurrency_limit": 1,
      "query_queue_cpu_used_pct_limit": 1,
      "query_queue_max_queued_queries": 1,
      "query_queue_mem_used_pct_limit": 1,
      "query_queue_pending_timeout_second": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetHtapQueryQueuesRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    
    Response results.
    
    **Range**
    
    - success
    - failed
  msg
    string    **Definition**
    
    Response error information.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "success",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
