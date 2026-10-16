# BatchSetSqlLimitingSwitch

Sql Limitbatch Set Switch New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sql-limiting/batch-set-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    database engine type
  --instance_ids.[N]
    required    array<string>    body    instance ID list
  --switch_on
    required    boolean    body    switch status
  --switch_type
    required    string    body    set switch type
```

## Examples

1. Run `hcloud DAS BatchSetSqlLimitingSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchSetSqlLimitingSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "instance_ids": [
      {}
    ],
    "switch_on": true,
    "switch_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS BatchSetSqlLimitingSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
