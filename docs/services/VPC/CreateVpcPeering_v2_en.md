# CreateVpcPeering

This API is used to create a VPC peering connection. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/vpc/peerings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --peering.accept_vpc_info.vpc_id
    required    string    body    ID of the VPC at one end of the VPC peering connection
  --peering.name
    required    string    body    VPC peering connection name.
    The value can contain 1 to 64 characters.
  --peering.request_vpc_info.vpc_id
    required    string    body    ID of the VPC at one end of the VPC peering connection
  --peering.accept_vpc_info.tenant_id
    optional    string    body    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  --peering.description
    optional    string    body    VPC peering description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --peering.request_vpc_info.tenant_id
    optional    string    body    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateVpcPeering/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateVpcPeering/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "peering": {
      "accept_vpc_info": {
        "tenant_id": "b433fedb577940bfa59abff86482ed1a",
        "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
      },
      "description": "string",
      "name": "peering-01",
      "request_vpc_info": {
        "tenant_id": "b433fedb577940bfa59abff86482ed1a",
        "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateVpcPeering/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  peering.id
    string    VPC peering connection ID
  peering.name
    string    VPC peering connection name.
    The value can contain 1 to 64 characters.
  peering.status
    string    VPC peering connection status.
    The value can be:
    - PENDING_ACCEPTANCE
    - REJECTED
    - EXPIRED
    - DELETED
    - ACTIVE
  peering.request_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peering.request_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peering.accept_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peering.accept_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peering.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  peering.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  peering.description
    string    VPC peering connection description
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "peering": {
    "accept_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "f583c072-0bb8-4e19-afb2-afb7c1693be5"
    },
    "description": "test description",
    "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
    "name": "test",
    "request_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "9daeac7c-a98f-430f-8e38-67f9c044e299"
    },
    "status": "ACTIVE"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
