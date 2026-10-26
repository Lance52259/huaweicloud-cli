# ListAutoScalingHistory

Query auto scaling history.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListAutoScalingHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListAutoScalingHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListAutoScalingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
