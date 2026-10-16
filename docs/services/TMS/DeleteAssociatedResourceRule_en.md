# DeleteAssociatedResourceRule

Disabling a specified rule by specifying setting_name and region_id

- Service: TMS (TMS)
- API Version: v1
- Request: `DELETE /v2/tms/associated-resources/rules/{{setting_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --setting_name
    required    string    path    Rule setting name
  --region_id
    required    array<string>    query    The set of regions where the rules to be disabled
```

## Examples

1. Run `hcloud TMS DeleteAssociatedResourceRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS DeleteAssociatedResourceRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "setting_name": "value"
  },
  "query": {
    "region_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud TMS DeleteAssociatedResourceRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  errors.[N].error_code
    string    error code
  errors.[N].error_msg
    string    error message
  errors.[N].setting_name
    string    Rule setting name
  errors.[N].region_id
    string    region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "string",
      "error_msg": "string",
      "region_id": "string",
      "setting_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
