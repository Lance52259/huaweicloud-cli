# BatchAssociateSecurityLevelToEntities

This API is used to associate a security level with multiple assets.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/asset/entities/security-level`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --guids.[N]
    required    array<string>    body    Asset GUIDs
  --security_level
    required    string    body    Security level
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchAssociateSecurityLevelToEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchAssociateSecurityLevelToEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "guids": [
      {}
    ],
    "security_level": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchAssociateSecurityLevelToEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
