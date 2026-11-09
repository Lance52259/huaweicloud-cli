# BatchAssociateClassificationToEntities

This API is used to associate a classification with multiple assets, including columns in data tables and OBS objects.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/entities/classification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "classification": {
      "create_time": 0,
      "create_user": "string",
      "description": "string",
      "guid": "string",
      "name": "string",
      "update_time": 0,
      "update_user": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
