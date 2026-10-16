# UpdateIpGroup

This API is used to update an IP address group.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/ip-groups/{{ip_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --ip_group.description
    optional    string    body    Describes the IP address group. The value can contain 0 to 255 characters and cannot contain <>.
  --ip_group.name
    optional    string    body    Specifies the name of the IP address group. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
```

## Examples

```bash
hcloud GA UpdateIpGroup --cli-profile=profileName --ip_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_group": {
    "associated_listeners": [
      {
        "listener_id": "1b11747a-b139-492f-9692-2df0b1c87193",
        "type": "BLACK"
      }
    ],
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
