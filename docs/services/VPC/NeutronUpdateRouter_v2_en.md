# NeutronUpdateRouter

This API is used to update a router. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/routers/{{router_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud VPC NeutronUpdateRouter/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateRouter/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "router": {
      "admin_state_up": true,
      "external_gateway_info": {
        "network_id": "value"
      },
      "name": "value",
      "routes": [
        {
          "destination": "value",
          "nexthop": "value"
        }
      ]
    }
  },
  "path": {
    "router_id": "value"
  }
}
```

```bash
hcloud VPC NeutronUpdateRouter/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
