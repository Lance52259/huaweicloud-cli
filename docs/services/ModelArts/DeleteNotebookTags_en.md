# DeleteNotebookTags

This API is used to delete the tags of a specified notebook instance. 
This API applies to the following scenario: When you need to clear or reorganize tags of a notebook instance, you can use this API to delete one or more tags. Before using this API, ensure that you have logged in to the system and have the permission to perform operations on the target notebook instance. After this API is called, the system deletes the specified tag. If the tag does not exist, no operation is performed. If you do not have the permission to perform operations on the specified notebook instance or the entered parameters are invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/notebooks/{{resource_id}}/tags/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**: Resource ID, for example, ID of a notebook instance.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  --tags.[N].key
    required    string    body    **Definition**: Key of a TMS tag.
    **Constraints**: The value can contain at most 128 characters and cannot start or end with **_sys_**. Only letters, digits, spaces, and special characters (_.:=+-@) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --tags.[N].value
    optional    string    body    **Definition**: Value of a TMS tag.
    **Constraints**: The value can contain at most 255 characters. Only letters, digits, spaces, and special characters (_.:/=+-@) are allowed.
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. Run `hcloud ModelArts DeleteNotebookTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts DeleteNotebookTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  },
  "query": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts DeleteNotebookTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
