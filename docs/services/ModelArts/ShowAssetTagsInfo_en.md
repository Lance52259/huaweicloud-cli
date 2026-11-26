# ShowAssetTagsInfo

This API is used to query the tag list on ModelArts.
It is used when you need to obtain the hierarchy and details of all tags in a tag category. Before using this API, ensure that you have the project access permission and know the type name of the target tag. The platform queries and returns the corresponding tag tree structure information from the object storage based on the tag type. Multiple languages are supported. If the tag does not exist or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/tags/{{tag_category}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**: Request header parameter, which is used to specify the language of the API response.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tag_category
    required    string    path    **Definition**: Tag category.
    **Constraints**: The value can contain 1 to 128 characters.
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts ShowAssetTagsInfo --cli-profile=profileName --project_id=value --tag_category=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        Content of the returned tag tree structure data file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Example of the tag tree structure data file content\n"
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
