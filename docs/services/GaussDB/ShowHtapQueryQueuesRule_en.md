# ShowHtapQueryQueuesRule

This API is used to query the switch status and thresholds of the current query queue.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/query-queue/rules`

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
```

## Examples

```bash
hcloud GaussDB ShowHtapQueryQueuesRule --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  query_queue_rule.query_queue_max_queued_queries
    integer    **Definition**
    
    Max. queuing queries.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0 or a positive integer
    
    **Default Value**
    
    1024
  query_queue_rule.query_queue_pending_timeout_second
    integer    **Definition**
    
    Max. queuing time (s).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0 or a positive integer
    
    **Default Value**
    
    300
  query_queue_rule.query_queue_concurrency_limit
    integer    **Definition**
    
    Max. queries that can be executed simultaneously.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  query_queue_rule.query_queue_mem_used_pct_limit
    integer    **Definition**
    
    Memory usage (%).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  query_queue_rule.query_queue_cpu_used_pct_limit
    integer    **Definition**
    
    CPU usage (%).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–100. The value **0** indicates no limit.
    
    **Default Value**
    
    0
  query_queue_rule.enable_query_queue_select
    string    **Definition**
    
    Whether the query queue is enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    
    false
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "query_queue_rule": [
    {
      "enable_query_queue_select": "true",
      "query_queue_concurrency_limit": 0,
      "query_queue_cpu_used_pct_limit": 0,
      "query_queue_max_queued_queries": 1024,
      "query_queue_mem_used_pct_limit": 0,
      "query_queue_pending_timeout_second": 300
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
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
