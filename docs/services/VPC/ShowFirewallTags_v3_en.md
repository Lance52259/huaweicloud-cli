# ShowFirewallTags

This API is used to query tags of a specific network ACL.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/firewalls/{{firewall_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --firewall_id
    required    string    path    The unique ID of a network ACL.
    The value is a string in UUID format.
    The network ACL with a given ID must exist.
```

## Examples

```bash
hcloud VPC ShowFirewallTags/v3 --cli-profile=profileName --project_id=value --firewall_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  tags.[N].value
    string    Tag value
  request_id
    string    Request ID
  sys_tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  sys_tags.[N].value
    string    Tag value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "95cedc2b-4b3d-4e5c-af29-74576daf5513",
  "tags": [
    {
      "key": "key5",
      "value": "value5"
    },
    {
      "key": "key1",
      "value": "value1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
