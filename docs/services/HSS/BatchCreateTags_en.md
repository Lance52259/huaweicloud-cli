# BatchCreateTags

This API is used to create tags in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**
    Resource ID defined by TMS. When HSS calls the API, the resource ID is the quota ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    None
  --resource_type
    required    string    path    **Definition**
    Resource type defined by TMS. When HSS calls the API, the resource type is **hss**.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    **Default Value**
    hss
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
```

## Examples

1. Run `hcloud HSS BatchCreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchCreateTags --skeleton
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
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud HSS BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
