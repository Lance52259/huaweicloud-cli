# ShowModifyHistory

This API is used to view change history of parameters of an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configuration-histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Explanation：**
    Instance ID.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  --limit
    optional    integer    query    **Explanation：**
    Maximum records to be queried
    **Constraints：**
    N/A
    **Values：**
    1 to 100。
    **Default value：**
    100: If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    **Explanation：**
    Index offset
    If offset is set to N, the query starts from the N+1 piece of data. The default value is 0, which indicates that the query starts from the first piece of data.
    **Constraints：**
    The value must be a non-negative number.
    **Values：**
    Non-negative integer
    **Default value：**
    0
  --parameter_name
    optional    string    query    **Explanation：**
    Parameter name. Fuzzy search is supported.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL ShowModifyHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --skeleton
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
    "parameter_name": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied": true,
      "appliedAt": "2022-09-20T11:17:04+0000",
      "new_value": "500",
      "old_value": "600",
      "parameter_name": "mongos.connPoolMaxShardedConnsPerHost",
      "update_result": "FAILED",
      "updatedAt": "2022-09-20T11:17:04+0000"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
