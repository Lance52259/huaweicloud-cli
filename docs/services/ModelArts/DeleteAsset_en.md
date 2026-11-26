# DeleteAsset

This API is used to delete a specified asset from ModelArts. You can use the **forceDelete** parameter to forcibly delete assets of the dataset type.
It is used when you need to clear assets that are no longer used or release storage resources. Before using this API, ensure that you have the project access permission and know the ID of the target asset. The platform will verify the existence, ownership, and usage status of the assets, disable and delete the assets, and return the asset IDs. If the asset does not exist, the asset is a preset asset and cannot be deleted, the model asset is still in use, or you do not have the required permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/assets/{{asset_id}}`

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
  --force_delete
    optional    boolean    query    **Definition**: Whether to delete data in the OBS bucket from the dataset. The value is of the Boolean type. The value **true** indicates that data in the OBS bucket is deleted. The value **false** indicates that only records are deleted.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts DeleteAsset --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    **Definition**: Asset ID.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "ae637b99211766277942cd98b340b3c6"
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
