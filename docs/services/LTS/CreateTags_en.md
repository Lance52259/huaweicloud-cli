# CreateTags

Adding a Tag

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource Type
  --action
    required    string    body    Tag adding mode
  --is_open
    required    boolean    body    Indicates whether to invoke external interfaces.
  --tags.[N].key
    required    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
```

## Examples

1. Run `hcloud LTS CreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "is_open": true,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud LTS CreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1836",
  "error_msg": "action is create or delete"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0203",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
