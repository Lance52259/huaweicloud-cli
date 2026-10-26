# UpdateVpcPeering

This API is used to update a VPC peering connection. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/vpc/peerings/{{peering_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --peering_id
    required    string    path    VPC peering connection ID
  --peering.description
    optional    string    body    VPC peering connection description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  --peering.name
    optional    string    body    VPC peering connection name.
    The value can contain 1 to 64 characters.
```

## Examples

```bash
hcloud VPC UpdateVpcPeering/v2 --cli-profile=profileName --peering_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "peering": {
    "accept_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "f583c072-0bb8-4e19-afb2-afb7c1693be5"
    },
    "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
    "name": "test2",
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
