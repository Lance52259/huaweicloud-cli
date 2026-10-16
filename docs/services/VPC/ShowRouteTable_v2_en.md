# ShowRouteTable

This API is used to query details about a route table.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/routetables/{{routetable_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --routetable_id
    required    string    path    Route table ID
```

## Examples

```bash
hcloud VPC ShowRouteTable/v2 --cli-profile=profileName --project_id=value --routetable_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  routetable.id
    string    Route table ID.
    
    The value must be in standard UUID format.
  routetable.name
    string    Route table name.
    
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  routetable.default
    boolean    Whether the route table is the default one.
    
    The value can be true (default route table) or false (custom route table).
  routetable.routes.[N].type
    string    Specifies the route type.
    Values:
    ecs (ECS)
    eni (NIC)
    vip (Virtual IP address)
    nat (NAT gateway)
    peering (VPC peering connection)
    vpn (VPN)
    dc (Direct Connect connection)
    cc (Cloud Connect connection)
    egw: VPC endpoint.
    er: enterprise router
    subeni: supplementary network interface.
    local: reserved CIDR block. The destination CIDR block of the route configured cannot overlap with that defined by local.
  routetable.routes.[N].destination
    string    Destination CIDR block of a route.
    The value must be in the valid CIDR format.
  routetable.routes.[N].nexthop
    string    Specifies the ID of the next hop in the route.
    Values:
    When type is ecs, the value is an ECS ID.
    When type is eni, the value is an extension NIC ID.
    When type is vip, the value is a virtual IP address.
    When type is nat, the value a NAT gateway ID.
    When type is peering, the value is a VPC peering connection ID.
    When type is vpn, the value is a VPN ID.
    When type is dc, the value is a Direct Connect connection ID.
    When type is cc, the value is a Cloud Connect connection ID.
    When type is set to egw, the value is a VPC endpoint ID.
    When type is set to er, the value is the ID of an enterprise router.
    When type is set to subeni, the value is the ID of a supplementary network interface.
  routetable.routes.[N].description
    string    Route description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  routetable.subnets.[N].id
    string    ID of the subnet associated with the route table.
  routetable.tenant_id
    string    Project ID
  routetable.vpc_id
    string    ID of the VPC that is associated with the route table.
  routetable.description
    string    Route table description.
    
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  routetable.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  routetable.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default": false,
  "description": "rtb",
  "id": "66df8c1f-d4f6-4a63-9abb-09701fe27b39",
  "name": "routetable",
  "routes": [
    {
      "destination": "100.64.0.0/10",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.1.0/24",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.0.0/24",
      "nexthop": "-",
      "system": false,
      "type": "local"
    },
    {
      "destination": "192.168.3.0/24",
      "nexthop": "7b201c9e-90bf-4309-8a1e-6d08ac0d1f18",
      "system": false,
      "type": "eni"
    }
  ],
  "subnets": [],
  "tenant_id": "26ae5181a416420998eb2093aaed84d9",
  "vpc_id": "545cc36a-453d-499d-9449-56925c5c86d7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
