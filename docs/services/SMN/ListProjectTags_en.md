# ListProjectTags

This API is used to query all tags of a resource type in a specified region.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the resource type.
    The type can be the following:
    smn_topic: topic
    smn_sms: SMS
    smn_application: mobile push
```

## Examples

```bash
hcloud SMN ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - key must be specified.
  tags.[N].values.[N]
    array<string>    Specifies the tag values.
    
    - Each tag contains a maximum of 10 values.
    
    - Values of the same tag must be unique.
    
    - It can contain a maximum of 256 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
