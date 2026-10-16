# UpdateTemplateGroupCollection

Modifies a transcoding template group set

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset/template-collection/transcodings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --collection_id
    required    string    body    Template group set ID<br/>
  --description
    optional    string    body    Template group set description<br/>
  --name
    optional    string    body    Template group set name<br/>
  --template_group_list.[N]
    optional    array<string>    body    Template group list<br/>
```

## Examples

1. Run `hcloud VOD UpdateTemplateGroupCollection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateTemplateGroupCollection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "collection_id": "value",
    "description": "value",
    "name": "value",
    "template_group_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateTemplateGroupCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
