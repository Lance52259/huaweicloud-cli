# BatchDeleteTags

This API is used to delete tags in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**
    Resource ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --resource_type
    required    string    path    **Definition**
    Resource type defined by TMS. When HSS calls the API, the resource type is HSS.
    **Constraints**
    N/A
    **Range**
    - **hss**
    **Default Value**
    N/A
  --tags.[N].key
    required    string    body    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --tags.[N].value
    required    string    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --sys_tags.[N].key
    optional    string    body    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --sys_tags.[N].value
    optional    string    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS BatchDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchDeleteTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud HSS BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
