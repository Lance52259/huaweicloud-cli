# UpdateRouteTable

This API is used to update a route table, including its name, description, and adding, updating, and deleting routes.

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/routetables/{{routetable_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --routetable_id
    required    string    path    Route table ID
  --routetable.description
    optional    string    body    Route table description.
    
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --routetable.name
    optional    string    body    Route table name.
    
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --routetable.routes.add.[N].description
    optional    string    body    Route description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --routetable.routes.add.[N].destination
    optional    string    body    Destination CIDR block of a route.
    The value must be in the valid CIDR format.
  --routetable.routes.add.[N].nexthop
    optional    string    body    Specifies the ID of the next hop in the route.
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
  --routetable.routes.add.[N].type
    optional    string    body    Specifies the route type.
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
  --routetable.routes.del.[N].description
    optional    string    body    Route description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --routetable.routes.del.[N].destination
    optional    string    body    Destination CIDR block of a route.
    The value must be in the valid CIDR format.
  --routetable.routes.del.[N].nexthop
    optional    string    body    Specifies the ID of the next hop in the route.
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
  --routetable.routes.del.[N].type
    optional    string    body    Specifies the route type.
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
  --routetable.routes.mod.[N].description
    optional    string    body    Route description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --routetable.routes.mod.[N].destination
    optional    string    body    Destination CIDR block of a route.
    The value must be in the valid CIDR format.
  --routetable.routes.mod.[N].nexthop
    optional    string    body    Specifies the ID of the next hop in the route.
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
  --routetable.routes.mod.[N].type
    optional    string    body    Specifies the route type.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateRouteTable/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateRouteTable/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "routetable": {
      "description": "string",
      "name": "string",
      "routes": {
        "add": [
          {
            "description": "string",
            "destination": "string",
            "nexthop": "string",
            "type": "string"
          }
        ],
        "del": [
          {
            "description": "string",
            "destination": "string",
            "nexthop": "string",
            "type": "string"
          }
        ],
        "mod": [
          {
            "description": "string",
            "destination": "string",
            "nexthop": "string",
            "type": "string"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value",
    "routetable_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC UpdateRouteTable/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "routetable": {
    "default": false,
    "description": "abc",
    "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
    "name": "routertable-789",
    "routes": [
      {
        "description": "abc",
        "destination": "10.10.10.0/24",
        "nexthop": "7c50463d-d36c-4417-aa85-cc11fa10f341",
        "type": "ecs"
      }
    ],
    "subnets": [
      {
        "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
      }
    ],
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
