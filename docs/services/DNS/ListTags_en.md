# ListTags

This API is used to query all tags of a specific resource.

- Service: DNS (DNS)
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
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    - DNS-public_zone: Public zone
    - DNS-private_zone: Private zone
    - DNS-public_recordset: Record set of a public zone
    - DNS-private_recordset: Record set of a private zone
    - DNS-ptr_record: PTR record
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DNS ListTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (This parameter is not verified in the search process.)
  tags.[N].values.[N]
    array<string>    Value list. Each value can contain a maximum of 255 Unicode characters. An asterisk (&ast;) is a reserved character. If the value starts with an asterisk, fuzzy matching will work for the string following the asterisk. If this parameter is not specified, any value is matched. All values are in the OR relationship.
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
