# CreateVpcRoute

This API is used to create a route.

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/vpc/routes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --route.destination
    required    string    body    Destination address in the CIDR notation format, for example, 192.168.200.0/24.
  --route.nexthop
    required    string    body    Next hop.
    
    If the route type is peering, enter the VPC peering connection ID.
  --route.type
    required    string    body    Route type.
    
    The value can be peering.
  --route.vpc_id
    required    string    body    ID of the VPC for which a route is to be added.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateVpcRoute/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateVpcRoute/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "route": {
      "destination": "192.168.200.0/24",
      "nexthop": "bdc3126d-d624-4752-9e5c-9d34eb7f0eb4",
      "type": "peering",
      "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateVpcRoute/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  route.id
    string    Route ID
  route.destination
    string    Destination address in the CIDR notation format, for example, 192.168.200.0/24.
  route.nexthop
    string    Next hop.
    If the route type is peering, enter the VPC peering connection ID.
  route.type
    string    Route type.
    The value can be peering.
  route.vpc_id
    string    ID of the VPC for which a route is to be added.
  route.tenant_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "route": {
    "destination": "192.168.200.0/24",
    "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
    "nexthop": "60c809cb-6731-45d0-ace8-3bf5626421a9",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "type": "peering",
    "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
