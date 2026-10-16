# RemoveDesignEntityTags

This API is used to delete an asset tag based on the ID of an asset (table or attribute).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/design/{{entity_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --entity_id
    required    string    path    Table ID, which is a string
  --tag
    required    string    query    Label name
  --attr_id
    optional    string    query    Attribute ID, which is a string
```

## Examples

1. Run `hcloud DataArtsStudio RemoveDesignEntityTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio RemoveDesignEntityTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "entity_id": "value",
    "project_id": "value"
  },
  "query": {
    "attr_id": "value",
    "tag": "value"
  }
}
```

```bash
hcloud DataArtsStudio RemoveDesignEntityTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value
    string    This parameter is returned by the API for adding a tag to a table or attribute or deleting a tag. If the value of vale is null, the operation is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": null
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
