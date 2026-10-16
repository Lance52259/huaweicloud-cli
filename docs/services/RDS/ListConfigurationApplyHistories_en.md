# ListConfigurationApplyHistories

Query Parameter Group Application History

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/apply-histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --config_id
    required    string    path    configuration ID
  --limit
    optional    integer    query    Query record count. Default is 10, cannot be negative, minimum value is 1, maximum value is 100.
  --offset
    optional    integer    query    Index position, offset. Start querying from the data offset by offset entries after the first data entry. The default is 0 (offsetting 0 entries means starting the query from the first data entry). It must be a number and cannot be negative.
```

## Examples

1. Run `hcloud RDS ListConfigurationApplyHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListConfigurationApplyHistories --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListConfigurationApplyHistories --cli-profile=profileName --cli-jsonInput=request.json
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
      "apply_result": "SUCCESS",
      "apply_time": "2025-08-05T11:11:50+0000",
      "error_code": "",
      "instance_id": "3b197204c9f8421690f2e671ee73a8a2in01",
      "instance_name": "hyq-create-meduim"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
