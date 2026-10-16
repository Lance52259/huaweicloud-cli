# ShowLogicalProcesses

This API is used to query logical sessions.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/logical-processes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --keyword
    optional    string    query    Keyword filtered by the session result. It is a fuzzy match field and can contain a maximum of 255 characters.
  --limit
    optional    integer    query    Maximum number of records to be queried.
    
    Value range: 1 to 128 If the parameter value is not specified, 10 is used by default.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value is 0 by default. The value must be a positive integer.
```

## Examples

1. Run `hcloud DDM ShowLogicalProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowLogicalProcesses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ShowLogicalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logical_processes": [
    {
      "command": "Query",
      "db": "None",
      "host": "127.0.0.1:54486",
      "id": "4564224",
      "info": "show processlist",
      "state": "starting",
      "time": "0",
      "user": "drdsagent"
    }
  ],
  "total_count": 125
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
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
