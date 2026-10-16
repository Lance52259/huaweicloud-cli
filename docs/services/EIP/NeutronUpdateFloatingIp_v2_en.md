# NeutronUpdateFloatingIp

Update a floating IP address. During the update, the ID of the floating IP address must be provided in the URL. If port_id is left blank, the floating IP address has been unbound from the port.

- Service: EIP (EIP)
- API Version: v2
- Request: `PUT /v2.0/floatingips/{{floatingip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --floatingip_id
    required    string    path    ID of the floating IP address
  --floatingip.port_id
    optional    string    body    Port ID
```

## Examples

```bash
hcloud EIP NeutronUpdateFloatingIp/v2 --cli-profile=profileName --floatingip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  floatingip.fixed_ip_address
    string    Private IP address of the associated port
  floatingip.floating_ip_address
    string    Floating IP address
  floatingip.floating_network_id
    string    External network ID. You can only use a fixed external network. You can use GET /v2.0/networks?router:external=True or GET /v2.0/networks?name={floating_network} or run the neutron net-external-list command to obtain information about the external network.
  floatingip.id
    string    ID of the floating IP address
  floatingip.port_id
    string    Port ID
  floatingip.router_id
    string    Router ID
  floatingip.status
    string    Floating IP address status. The value can be ACTIVE, DOWN, or ERROR. DOWN: The floating IP address is unbound. ACTIVE: The floating IP address is bound. ERROR: The floating IP address is abnormal.
  floatingip.tenant_id
    string    Project ID
  floatingip.dns_name
    string    DNS name (supported only in Guangzhou)
  floatingip.dns_domain
    string    DNS domain address (supported only in Guangzhou)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "floatingip": {
    "dns_domain": "compute.hwclouds-dns.com.",
    "dns_name": "ecs-88-99-103-61",
    "fixed_ip_address": null,
    "floating_ip_address": "88.88.215.205",
    "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
    "id": "b997e0d4-3359-4c74-8f88-bc0af81cd5a2",
    "port_id": null,
    "router_id": null,
    "status": "DOWN",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
