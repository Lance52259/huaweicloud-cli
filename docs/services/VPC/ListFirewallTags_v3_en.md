# ListFirewallTags

This API is used to query all tags of network ACLs in a specific project.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/firewalls/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried
    The value can be from 1 to 1000.
    The default value is 1000.
  --offset
    optional    integer    query    The index position. The query starts from the next piece of data indexed by this parameter.
    The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud VPC ListFirewallTags/v3 --cli-profile=profileName --project_id=value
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
  "request_id": "65ae533b-f32c-49df-9b5d-e55eda8f2c25",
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
