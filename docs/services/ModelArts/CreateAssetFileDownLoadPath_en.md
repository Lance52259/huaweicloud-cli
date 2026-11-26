# CreateAssetFileDownLoadPath

This API is used to obtain a path for downloading the temporary signature file of a specified asset on ModelArts.
It is used when you need to download file resources associated with an asset via a valid download link. Before using this API, ensure that you have the project access permission and know the ID of the target asset. If the asset does not exist or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/assets/{{asset_id}}/resources/file-path/sign`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    path    **Parameter description**: asset ID.
    **Constraints**: 1 to 36 characters, including letters, digits, underscores (_), and hyphens (-).
    **Value range**: N/A
    **Default value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
  --expires
    optional    integer    body    **Definition**: Time when the URL with authorization information expires.
    **Constraints**: 0 to 86400
    **Range**: N/A
    **Default Value**: **3000**
  --path
    optional    string    body    **Definition**: Object name of the file to be downloaded.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateAssetFileDownLoadPath --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateAssetFileDownLoadPath --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "expires": 0,
    "path": "string"
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateAssetFileDownLoadPath --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  signedurl
    string    **Definition**: Temporary path for downloading asset files.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "signedurl": "https://xxx"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
