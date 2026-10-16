# ListSubNetworkInterfaceTags

This API is used to query all tags of supplementary network interfaces in a project.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/sub-network-interfaces/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPC ListSubNetworkInterfaceTags/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key
    The key cannot be left blank.
    Maximum length: 128
  tags.[N].values.[N]
    array<string>    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  request_id
    string    Request ID
  total_count
    integer    Resource quantity
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "a0252d78-4c11-4e72-9705-0661e3545ba7",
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
        "value2"
      ]
    },
    {
      "key": "key3",
      "values": [
        "value3"
      ]
    },
    {
      "key": "key4",
      "values": [
        "value4"
      ]
    },
    {
      "key": "key5",
      "values": [
        "value5"
      ]
    },
    {
      "key": "keyyyy",
      "values": [
        "value2"
      ]
    }
  ],
  "total_count": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
