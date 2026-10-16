# ListAutoScalingHistory

Query auto scaling history.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --limit
    optional    integer    query    **Description**：
    
    Number of records to query.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    1-100
    
    **Default**：
    
    10
  --offset
    optional    integer    query    **Description**：
    
    offset.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    0
  --strategy_type
    optional    string    query    **Description**：
    
    Scaling strategy type to query.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - FLAVOR_SCALING: flavor scaling
    - READ_ONLY_SCALING: read-only scaling
    
    **Default**：
    
    FLAVOR_SCALING。
```

## Examples

1. Run `hcloud RDS ListAutoScalingHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListAutoScalingHistory --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "strategy_type": "value"
  }
}
```

```bash
hcloud RDS ListAutoScalingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "created_at": 1788260274459,
      "id": "sgde51b8-714f-4e9d-8460-fa45ee2e10f7",
      "instance_id": "3746f632e5754a77a638f3da07e4c0f6in01",
      "original_value": "rds.mysql.n1.large.4.ha",
      "result": "SUCCESSFUL",
      "scaling_type": "ENLARGE_FLAVOR",
      "target_value": "rds.mysql.n1.xlarge.4.ha"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
