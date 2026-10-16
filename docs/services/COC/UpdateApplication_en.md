# UpdateApplication

Update Application.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/applications/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Application ID.
  --name
    required    string    body    The name of the modified application.
  --description
    optional    string    body    Description。
  --is_collection
    optional    boolean    body    Whether to collect.
```

## Examples

1. Run `hcloud COC UpdateApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateApplication --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "is_collection": true,
    "name": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    The ID of the modified application.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
