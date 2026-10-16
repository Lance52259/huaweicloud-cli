# NovaListNetworks

This API is used to query the networks available to a tenant.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/os-networks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    -
```

## Examples

```bash
hcloud ECS NovaListNetworks --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  networks.[N].id
    string    Specifies the network ID in UUID format.
  networks.[N].label
    string    Specifies the network name.
  networks.[N].broadcast
    string    The value can only be null.
  networks.[N].cidr
    string    The value can only be null.
  networks.[N].cidr_v6
    string    The value can only be null.
  networks.[N].dns1
    string    The value can only be null.
  networks.[N].dns2
    string    The value can only be null.
  networks.[N].gateway
    string    The value can only be null.
  networks.[N].gateway_v6
    string    The value can only be null.
  networks.[N].netmask
    string    The value can only be null.
  networks.[N].netmask_v6
    string    The value can only be null.
  networks.[N].bridge
    string    The value is fixed to be null and is in UUID format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "broadcast": null,
      "cidr": null,
      "cidr_v6": null,
      "dns1": null,
      "dns2": null,
      "gateway": null,
      "gateway_v6": null,
      "id": "04468f37-500a-4a80-88da-af823e7a1d6c",
      "label": "network_demo1",
      "netmask": null,
      "netmask_v6": null
    },
    {
      "broadcast": null,
      "cidr": null,
      "cidr_v6": null,
      "dns1": null,
      "dns2": null,
      "gateway": null,
      "gateway_v6": null,
      "id": "1fcff959-21d0-4ba8-976a-974cb564c977",
      "label": "network_demo2",
      "netmask": null,
      "netmask_v6": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
