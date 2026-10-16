# ListSlowLogAnalysis

Query Slow Log V3

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log-analysis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --end_date
    required    number    query    **Parameter Explanation**：
    
    End time.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --start_date
    required    number    query    **Parameter Explanation**：
    
    Start time.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --limit
    optional    integer    query    **Parameter Explanation**：
    
    Pagination parameters: Number of records per page.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than 0 and less than or equal to 128.
    
    **Default Value**：
    
    The default value is 10.
  --offset
    optional    integer    query    **Parameter Explanation**：
    
    Page parameter: Starting value.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than or equal to 0.
    
    **Default Value**：
    
    The default value is 0.
  --order
    optional    string    query    **Parameter Explanation**：
    
    Sort.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

1. Run `hcloud DDM ListSlowLogAnalysis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListSlowLogAnalysis --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": 1,
    "limit": 1,
    "offset": 1,
    "order": "value",
    "start_date": 1
  }
}
```

```bash
hcloud DDM ListSlowLogAnalysis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slowLogList": [],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
