# AssociateClassificationToEntity

This API is used to associate a classification with one or more assets with specified GUIDs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/entities/guid/{{guid}}/classification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --guid
    required    string    path    Asset GUID
  --name
    required    string    body    Classification name
  --create_time
    optional    number    body    Classification creation time
  --create_user
    optional    string    body    User who created the classification
  --description
    optional    string    body    Classification description
  --guid
    optional    string    body    Classification GUID
  --update_time
    optional    number    body    Classification update time
  --update_user
    optional    string    body    User who performs an update
```

## Examples

1. Run `hcloud DataArtsStudio AssociateClassificationToEntity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "create_time": 1,
    "create_user": "value",
    "description": "value",
    "guid": "value",
    "name": "value",
    "update_time": 1,
    "update_user": "value"
  },
  "path": {
    "guid": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
