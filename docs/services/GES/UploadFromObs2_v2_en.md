# UploadFromObs2

This API is used to import metadata from OBS.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/metadata/upload-from-obs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metadata_path
    required    string    body    Path for storing the metadata
  --name
    required    string    body    Metadata name
  --description
    optional    string    body    Metadata description
  --encryption.enable
    optional    boolean    body    Whether to enable data encryption
  --encryption.master_key_id
    optional    string    body    ID of the user master key created by the Data Encryption Workshop (DEW) on HUAWEI CLOUD in the project where the graph is created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES UploadFromObs2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES UploadFromObs2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "encryption": {
      "enable": true,
      "master_key_id": "string"
    },
    "metadata_path": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GES UploadFromObs2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Metadata ID
  name
    string    Metadata name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "d30d2e94-f2ee-4344-af49-eb27fd002eea",
  "name": "test_schema"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.2067",
  "error_msg": "test_schema The name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
