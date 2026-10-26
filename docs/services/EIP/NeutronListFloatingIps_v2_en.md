# NeutronListFloatingIps

Query all floating IP addresses accessible to the tenant submitting the request. 

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v2.0/floatingips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --fixed_ip_address
    optional    string    query    Private IP address of the associated port
  --floating_ip_address
    optional    string    query    Floating IP address
  --floating_network_id
    optional    string    query    External network ID. You can only use a fixed external network. You can use GET /v2.0/networks?router:external=True or GET /v2.0/networks?name={floating_network} or run the neutron net-external-list command to obtain information about the external network.
  --id
    optional    string    query    ID of the floating IP address
  --limit
    optional    integer    query    Number of items displayed on each page
  --marker
    optional    string    query    ID of the last record on the previous page. If the marker value is invalid, error code 400 will be returned.
  --page_reverse
    optional    boolean    query    Page direction. The value can be True or False.
  --port_id
    optional    string    query    Port ID
  --router_id
    optional    string    query    Router ID
  --tenant_id
    optional    string    query    Project ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP NeutronListFloatingIps/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP NeutronListFloatingIps/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "fixed_ip_address": "value",
    "floating_ip_address": "value",
    "floating_network_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "port_id": "value",
    "router_id": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP NeutronListFloatingIps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  floatingips.[N].fixed_ip_address
    string    Private IP address of the associated port
  floatingips.[N].floating_ip_address
    string    Floating IP address
  floatingips.[N].floating_network_id
    string    External network ID. You can only use a fixed external network. You can use GET /v2.0/networks?router:external=True or GET /v2.0/networks?name={floating_network} or run the neutron net-external-list command to obtain information about the external network.
  floatingips.[N].id
    string    ID of the floating IP address
  floatingips.[N].port_id
    string    Port ID
  floatingips.[N].router_id
    string    Router ID
  floatingips.[N].status
    string    Floating IP address status. The value can be ACTIVE, DOWN, or ERROR. DOWN: The floating IP address is unbound. ACTIVE: The floating IP address is bound. ERROR: The floating IP address is abnormal.
  floatingips.[N].tenant_id
    string    Project ID
  floatingips.[N].project_id
    string    Project ID
  floatingips.[N].dns_name
    string    DNS name (supported only in Guangzhou)
  floatingips.[N].dns_domain
    string    DNS domain address (supported only in Guangzhou)
  floatingips.[N].created_at
    string    Time (UTC) when the floating IP address is assigned. Format: YYYY-MM-DDTHH:MM:SS
  floatingips.[N].updated_at
    string    Time (UTC) when the floating IP address is updated. Format: YYYY-MM-DDTHH:MM:SS
  floatingips_links.[N].href
    string    Page URL
  floatingips_links.[N].rel
    string    next: Next page previous: Previous page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "floatingips": [
    {
      "created_at": "2017-10-19T12:21:28",
      "dns_domain": "compute.hwclouds-dns.com.",
      "dns_name": "ecs-88-99-103-61",
      "fixed_ip_address": null,
      "floating_ip_address": "99.99.99.84",
      "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
      "id": "1a3a2818-d9b4-4a9c-8a19-5252c499d1cd",
      "port_id": null,
      "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "router_id": null,
      "status": "DOWN",
      "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "updated_at": "2018-07-30T12:52:13"
    }
  ],
  "floatingips_links": [
    {
      "href": "https://network.region.cn-southwest-2.hwclouds.com/v2.0/floatingips.json?limit=2000\u0026marker=000a6144-5010-46f2-bf06-6a1c94477ea3\u0026page_reverse=true",
      "rel": "previous"
    },
    {
      "href": "https://network.region.cn-southwest-2.hwclouds.com/v2.0/floatingips.json?limit=2000\u0026marker=d445e537-bc81-4039-9c7b-f9c1f5c73c78",
      "rel": "next"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
