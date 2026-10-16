# ShowNotebookTags

This API is used to query the tags of notebook instances in the current project. 
This API applies to the following scenario: When you need to manage or collect statistics on notebook instances, you can use this API to query notebook instances with a specified tag or all tags. Before using this API, ensure that you have logged in to the system and have the access permission. You can specify a workspace or query all workspaces by default. After this API is called, the system returns the tag list of the specified notebook instance, including the tag name and tag value. If you do not have the permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

```bash
hcloud ModelArts ShowNotebookTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**: Tag key.
    **Range:** The value allows up to 128 characters, including letters, digits, spaces, and the following special characters: _ . : = + - @. The value cannot start or end with a space or start with **_sys_**.
  tags.[N].values.[N]
    array<string>    **Definition**: Merged tag values with the same key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "model_version",
      "values": [
        "0.1",
        "0.2"
      ]
    },
    {
      "key": "conda_version",
      "values": [
        "10.2",
        "11.0"
      ]
    }
  ]
}
```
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
