# RejectVpcPeering

After tenant A requests to create a VPC peering connection with a VPC of tenant B, the VPC peering connection takes effect only after tenant B accepts the request. This API is used by a tenant to reject a VPC peering connection request initiated by another tenant. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/vpc/peerings/{{peering_id}}/reject`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --peering_id
    required    string    path    VPC peering connection ID
```

## Examples

```bash
hcloud VPC RejectVpcPeering/v2 --cli-profile=profileName --peering_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    VPC peering connection ID
  name
    string    VPC peering connection name.
    The value can contain 1 to 64 characters.
  status
    string    VPC peering connection status.
    The value can be:
    - PENDING_ACCEPTANCE
    - REJECTED
    - EXPIRED
    - DELETED
    - ACTIVE
  request_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  request_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  accept_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  accept_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  description
    string    VPC peering connection description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accept_vpc_info": {
    "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
    "vpc_id": "f583c072-0bb8-4e19-afb2-afb7c1693be5"
  },
  "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
  "name": "test",
  "request_vpc_info": {
    "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
    "vpc_id": "9daeac7c-a98f-430f-8e38-67f9c044e299"
  },
  "status": "REJECTED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
