# ListInstancesConfigurations

Query the instance list of application parameter templates

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/query-instances`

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
    required    string    path    Configuration ID
  --limit
    optional    integer    query    Query record count. Default is 10, cannot be negative, minimum value is 1, maximum value is 100.
  --offset
    optional    integer    query    Index position, offset. Start querying from the data offset by offset entries after the first data entry. The default is 0 (offset 0 entries, indicating querying starts from the first data entry). It must be a number and cannot be negative.
```

## Examples

1. Run `hcloud RDS ListInstancesConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesConfigurations --skeleton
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
hcloud RDS ListInstancesConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "entity_id": "70308e5ca5dd4555be02a596ecd3e5acin01",
      "entity_name": "lixu"
    }
  ],
  "instance_count_limit": 1000,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
