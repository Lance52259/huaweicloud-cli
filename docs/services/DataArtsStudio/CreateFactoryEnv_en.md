# CreateFactoryEnv

Create environment variables

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/factory/env`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workspace ID
  --params.[N].desc
    optional    string    body    Description Information
  --params.[N].name
    optional    string    body    Environment Variable Name
  --params.[N].type
    optional    string    body    Environment Variable Type
  --params.[N].value
    optional    string    body    Environment Variable Value
```

## Examples

1. Run `hcloud DataArtsStudio CreateFactoryEnv --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactoryEnv --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "params": [
      {
        "desc": "value",
        "name": "value",
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateFactoryEnv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Values are true or false
  status_code
    integer    200 indicates successful return
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "status_code": 200
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
