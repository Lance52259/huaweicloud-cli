# ListProjectTags

This API is used to query all used tags in the current project of a tenant.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Definition**
    Resource type defined by TMS. When HSS calls the API, the resource type is **hss**.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    **Default Value**
    hss
```

## Examples

```bash
hcloud HSS ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  tags.[N].values.[N]
    array<string>    **Definition**
    List of tag values.
    **Constraints**
    N/A
    **Range**
    Each value contains 1 to 256 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "The tag key.",
      "values": [
        "Label value 1",
        "Label value 2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
