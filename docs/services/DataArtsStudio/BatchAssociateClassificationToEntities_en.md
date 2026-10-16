# BatchAssociateClassificationToEntities

This API is used to associate a classification with multiple assets, including columns in data tables and OBS objects.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/entities/classification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --classification.name
    required    string    body    Classification name
  --guids.[N]
    required    array<string>    body    List of data assets
  --classification.create_time
    optional    number    body    Classification creation time
  --classification.create_user
    optional    string    body    User who created the classification
  --classification.description
    optional    string    body    Classification description
  --classification.guid
    optional    string    body    Classification GUID
  --classification.update_time
    optional    number    body    Classification update time
  --classification.update_user
    optional    string    body    User who performs an update
```

## Examples

1. Run `hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "classification": {
      "create_time": 1,
      "create_user": "value",
      "description": "value",
      "guid": "value",
      "name": "value",
      "update_time": 1,
      "update_user": "value"
    },
    "guids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
