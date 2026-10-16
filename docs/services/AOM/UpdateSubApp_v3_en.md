# UpdateSubApp

This API is used to modify a sub-application.

- Service: AOM (AOM)
- API Version: v3
- Request: `PUT /v1/sub-applications/{{sub_app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --sub_app_id
    required    string    path    Sub-application ID.
  --name
    required    string    body    Sub-application name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    Description, which can contain up to 255 characters.
  --display_name
    optional    string    body    Display name of a sub-application, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
```

## Examples

1. Run `hcloud AOM UpdateSubApp/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateSubApp/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "display_name": "value",
    "name": "value"
  },
  "path": {
    "sub_app_id": "value"
  }
}
```

```bash
hcloud AOM UpdateSubApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
