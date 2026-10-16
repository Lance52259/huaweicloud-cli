# ListResourceInstanceTag

This API is used to query the tags of a resource.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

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
    Length: 1 to 128 characters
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
```

## Examples

```bash
hcloud HSS ListResourceInstanceTag --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  tags.[N].value
    string    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  sys_tags.[N].key
    string    **Definition**
    Key.
    **Constraints**
    The key cannot be empty.
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  sys_tags.[N].value
    string    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sys_tags": [
    {
      "key": "_sys_enterprise_project_id",
      "value": "0"
    }
  ],
  "tags": [
    {
      "key": "2d0fe7824005bf001220ad9d892e86f8af44XXXXXXXXXXX",
      "value": "HSSTestValue1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
