# ListInstancesResourceMetrics

Query the monitoring dashboard list

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/resource-monitoring`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    query    Engine type
  --limit
    optional    string    query    Number of data records to query
  --offset
    optional    string    query    Index position, offset
  --order
    optional    string    query    Sort order
  --search_field
    optional    string    query    Search field
  --sort_field
    optional    string    query    Sort field
```

## Examples

1. Run `hcloud RDS ListInstancesResourceMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesResourceMetrics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "limit": "value",
    "offset": "value",
    "order": "value",
    "search_field": "value",
    "sort_field": "value"
  }
}
```

```bash
hcloud RDS ListInstancesResourceMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_monitoring_infos": [
    {
      "active_connections": "8",
      "cpu": "1",
      "cpu_usage": "12.32",
      "disk_usage": "7.54",
      "engine_name": "postgresql",
      "engine_version": "11.18",
      "id": "0d8b0f192bez22acbc6c2f9966da791ein03",
      "instance_state": {
        "status": "normal",
        "wait_restart_for_params": true
      },
      "iops": "0.31",
      "mem": "2",
      "memory_usage": "15.68",
      "name": "rds_001",
      "qps": "8.25",
      "readonlyInstanceResourceMonitoringInfo": [],
      "slow_sql": "2.3",
      "tps": "1.32",
      "type": "Single"
    },
    {
      "active_connections": "3",
      "cpu": "2",
      "cpu_usage": "22.32",
      "disk_usage": "17.24",
      "engine_name": "postgresql",
      "engine_version": "12.13",
      "id": "a3dwqf192bez22acbc6c2asdz6da791ein03",
      "instance_state": {
        "status": "abnormal",
        "wait_restart_for_params": false
      },
      "iops": "0.51",
      "mem": "4",
      "memory_usage": "25.68",
      "name": "rds_002",
      "qps": "3.25",
      "readonlyInstanceResourceMonitoringInfo": [],
      "slow_sql": "3.2",
      "tps": "4.32",
      "type": "Ha"
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
