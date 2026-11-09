# NeutronCreateFloatingIp

Use GET /v2.0/networks?router:external=True or run the neutron net-external-list command to obtain the UUID of the external network required for assigning a floating IP address. 

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/floatingips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --floatingip.floating_network_id
    required    string    body    External network ID. You can only use a fixed external network. You can use GET /v2.0/networks?router:external=True or GET /v2.0/networks?name={floating_network} or run the neutron net-external-list command to obtain information about the external network.
  --floatingip.fixed_ip_address
    optional    string    body    Private IP address of the associated port
  --floatingip.floating_ip_address
    optional    string    body    Floating IP address
  --floatingip.port_id
    optional    string    body    Port ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP NeutronCreateFloatingIp/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP NeutronCreateFloatingIp/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "floatingip": {
      "fixed_ip_address": "string",
      "floating_ip_address": "string",
      "floating_network_id": "string",
      "port_id": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP NeutronCreateFloatingIp/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "floatingip": {
    "dns_domain": "compute.hwclouds-dns.com.",
    "dns_name": "ecs-88-99-103-61",
    "fixed_ip_address": null,
    "floating_ip_address": "88.88.215.205",
    "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
    "id": "1a3a2818-d9b4-4a9c-8a19-5252c499d1cd",
    "port_id": null,
    "router_id": null,
    "status": "DOWN",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
