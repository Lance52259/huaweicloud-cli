# NeutronUpdateRouter

This API is used to update a router. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/routers/{{router_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --router_id
    required    string    path    Router ID
  --router.admin_state_up
    optional    boolean    body    Administrative state of the resource.
    The value can be true or false.
    The value can only be true.
  --router.external_gateway_info.network_id
    optional    string    body    External network ID.
    To query the information of an external network, set GET /v2.0/networks?router:external=True or use neutron net-external-list.
  --router.name
    optional    string    body    Router name.
    The value can contain no more than 64 characters and only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    If the name is not left blank, the name must be unique.
  --router.routes.[N].destination
    optional    string    body    Rout destination.
    IP address range.
    Only the default route can be configured and its value can only be 0.0.0.0/0.
  --router.routes.[N].nexthop
    optional    string    body    Next hop IP address.
    IPv4 address.
    The next hop can only be set to IP addresses in the associated subnets.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronUpdateRouter/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateRouter/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "router": {
      "admin_state_up": true,
      "external_gateway_info": {
        "network_id": "string"
      },
      "name": "string",
      "routes": [
        {
          "destination": "string",
          "nexthop": "string"
        }
      ]
    }
  },
  "path": {
    "router_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronUpdateRouter/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  router.admin_state_up
    boolean    Administrative state of the resource. The value can only be true.
    The value can be true or false.
    The value can only be true.
  router.external_gateway_info.enable_snat
    boolean    Whether to enable SNAT.
    The value can be true or false. The default value is false.
  router.external_gateway_info.network_id
    string    External network ID.
  router.id
    string    Router ID
  router.name
    string    Router name.
    The value can contain no more than 64 characters and only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    If the name is not left blank, the name must be unique.
  router.routes.[N].destination
    string    Rout destination.
    IP address range.
    Only the default route can be configured and its value can only be 0.0.0.0/0.
  router.routes.[N].nexthop
    string    Next hop IP address.
    IPv4 address.
    The next hop can only be set to IP addresses in the associated subnets.
  router.status
    string    Router status.
    The value can be ACTIVE, DOWN, or ERROE.
  router.tenant_id
    string    Project ID
  router.project_id
    string    Project ID
  router.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  router.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "router": {
    "admin_state_up": true,
    "external_gateway_info": {
      "enable_snat": false,
      "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
    },
    "id": "f5dbdfe0-86f9-4b0a-9a32-6be143f0a076",
    "name": "router-220",
    "routes": [],
    "status": "ACTIVE",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
