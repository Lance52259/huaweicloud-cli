# ListResourceTags

This API is used to query all resource tags.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    path    Specifies the resource type.
    
    **cph-server**: cloud phone server
```

## Examples

```bash
hcloud CPH ListResourceTags --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key.
    
    - A key can contain a maximum of 127 Unicode characters.
    - A key cannot be left blank, start or end with a space, nor start with **_sys_**. A key can contain letters, digits, spaces, and special characters _.:=+-@ of any language.
  tags.[N].value
    string    Specifies the list of tag values.
    
    - Each tag value can contain a maximum of 255 Unicode characters.
    - A tag value cannot be left blank nor start or end with a space. It can contain letters, digits, spaces, and special characters _.:=+-@.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
