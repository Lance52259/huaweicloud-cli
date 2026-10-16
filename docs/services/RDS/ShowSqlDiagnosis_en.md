# ShowSqlDiagnosis

Query SQL diagnosis details

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/diagnosis/sql`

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
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --category
    required    string    query    **Description**：
    
    Instance diagnosis type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - disk (Only this value is currently supported)
    
    **Default**：
    
    None.
  --subcategory
    required    string    query    **Description**：
    
    SQL diagnosis type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - time (Long execution time)
    - temp (Temporary table type)
    - sort (Sorting type)
    - ddl (DDL type)
    
    **Default**：
    
    None.
  --limit
    optional    string    query    **Description**：
    
    Number of records to query. The default value is 10, the minimum value is 1, and the maximum value is 100.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    10
  --offset
    optional    string    query    **Description**：
    
    Index position, offset. Data is queried starting from the record after the offset specified by this parameter. The default value is 0 (indicating that data is queried from the first record). The value must be a number and cannot be negative.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    0
```

## Examples

1. Run `hcloud RDS ShowSqlDiagnosis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ShowSqlDiagnosis --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "limit": "value",
    "offset": "value",
    "subcategory": "value"
  }
}
```

```bash
hcloud RDS ShowSqlDiagnosis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "db": "test",
      "host": "11.%",
      "id": 12,
      "sql": "select * from test",
      "start_time": 1776081705,
      "user": "userx"
    },
    {
      "db": "test",
      "host": "10.%",
      "id": 13,
      "sql": "select count(*) from test",
      "start_time": 1776081705,
      "user": "user1"
    }
  ],
  "total": 10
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
