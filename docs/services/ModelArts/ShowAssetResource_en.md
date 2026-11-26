# ShowAssetResource

This API is used to obtain resource files, such as description documents and chip configurations, in the **resource** and **doc** directories of a specified asset on ModelArts.
It is used when you need to view additional documents, configuration files, or other static resources of an asset. Before using this API, ensure that you have the project access permission and know the target asset ID and resource file name. The platform reads the corresponding file based on the asset ID and resource name, and automatically returns the content in the corresponding format based on the file type. If the asset does not exist or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/{{asset_id}}/resources`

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
  --resource_name
    required    string    query    **Definition**: Static resource name.
    **Constraints**: Currently, only the README file (**docs**/**RELEASE.md**) can be queried.
    **Range**: N/A
    **Default Value**: N/A
  --check_locale
    optional    boolean    query    **Definition**: Whether to combine region information during resource query. If this parameter is set to **false**, the **docs**/**RELEASE.md** file is directly queried. If this parameter is set to **true**, the file with region information is preferentially matched (the request header specifies**x-language**, for example, querying **docs/RELEASE_en-US.md** in English).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowAssetResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowAssetResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "check_locale": true,
    "resource_name": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowAssetResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        Binary stream of the resource file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"# Example README file content\n# Pangu-AIKits-ImageSearch-Large-Tagging\n# Version: 0.1.7\n# Description: The model supports the image search tagging capability on MA Studio for the first time.\n"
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
