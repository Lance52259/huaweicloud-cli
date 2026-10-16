# NovaShowServerIP

This API is used to query the specified network of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/ips/{{networkName}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --networkName
    required    string    path    Specifies the ECS network name.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaShowServerIP --cli-profile=profileName --project_id=value --networkName=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}.[N].addr
    string    Specifies the IP address.
  {*}.[N].version
    integer    Specifies the type of an IP address. The value of this parameter can be 4 or 6.
    
    4: The type of the IP address is IPv4.
    6: The type of the IP address is IPv6.
  {*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address. This is an extended attribute.
  {*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address assignment mode. This is an extended attribute.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "demo_net": [
    {
      "addr": "10.0.0.4",
      "version": 4
    },
    {
      "addr": "192.150.73.132",
      "version": 4
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
