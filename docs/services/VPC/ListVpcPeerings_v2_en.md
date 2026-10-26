# ListVpcPeerings

This API is used to query all VPC peering connections accessible to the tenant submitting the request. The connections are filtered based on the filtering criteria. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/vpc/peerings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    optional    string    query    Filter by peering connection ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by peering connection name.
    
    The name can contain a maximum of 64 characters.
  --status
    optional    string    query    Filter by status.
    
    - PENDING_ACCEPTANCE
    - REJECTED
    - EXPIRED
    - DELETED
    - ACTIVE
  --tenant_id
    optional    string    query    Filter by project ID.
  --vpc_id
    optional    string    query    Filter by VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVpcPeerings/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVpcPeerings/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "status": "value",
    "tenant_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVpcPeerings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  peerings.[N].id
    string    VPC peering connection ID
  peerings.[N].name
    string    VPC peering connection name.
    The value can contain 1 to 64 characters.
  peerings.[N].status
    string    VPC peering connection status.
    The value can be:
    - PENDING_ACCEPTANCE
    - REJECTED
    - EXPIRED
    - DELETED
    - ACTIVE
  peerings.[N].request_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peerings.[N].request_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peerings.[N].accept_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peerings.[N].accept_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peerings.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  peerings.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  peerings.[N].description
    string    VPC peering connection description
  peerings_links.[N].href
    string    API link
  peerings_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "peerings": [
    {
      "accept_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b61c74a1-aa59-4316-87d7-6366f7b48872"
      },
      "created_at": "2019-11-22T03:56:14",
      "description": "",
      "id": "195e6366-39b7-42ec-b7ce-4c8102bdfafd",
      "name": "peering-81cf",
      "request_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b2e0f0be-7454-48cf-a833-f46fe224b254"
      },
      "status": "ACTIVE",
      "updated_at": "2019-11-22T03:56:14"
    },
    {
      "accept_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b61c74a1-aa59-4316-87d7-6366f7b48872"
      },
      "created_at": "2019-11-18T07:02:08",
      "description": "",
      "id": "3049c814-1e39-4a74-a263-375c6fb1c12d",
      "name": "peering-28ae",
      "request_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "db28e2f1-85c8-4135-a568-cb47e290d70e"
      },
      "status": "ACTIVE",
      "updated_at": "2019-11-18T07:02:08"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
