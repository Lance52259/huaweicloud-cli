# ListVpcPeeringInfos

This API is used to query information about all VPC peering connections, including the names of the VPC peering connections and information about the VPCs at both ends.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/vpc/peering-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    optional    array<string>    query    **Definition**
    VPC peering connection ID. If this parameter is specified, resources are filtered by ID. Multiple IDs can be specified for filtering.
    **Range**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of resources returned on each page.
    **Range**
    0 to 2000
  --marker
    optional    string    query    **Definition**
    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    **Range**
    The value can be the ID of a VPC peering connection.
  --name
    optional    array<string>    query    **Definition**
    VPC peering connection name. If this parameter is specified, resources are filtered by name. Multiple names can be specified for filtering.
    **Range**
    N/A
  --status
    optional    string    query    **Definition**
    VPC peering connection status. If this parameter is specified, resources are filtered by status.
    **Range**
    - **PENDING_ACCEPTANCE**
    - **REJECTED**
    - **EXPIRED**
    - **DELETED**
    - **ACTIVE**
  --tenant_id
    optional    string    query    **Definition**
    Project ID of the VPC peering connection. If this parameter is specified, VPC peering connections are filtered by project ID.
    **Range**
    N/A
  --vpc_id
    optional    array<string>    query    **Definition**
    IDs of the VPCs that the VPC peering connection connects. If this parameter is specified, VPC peering connections are filtered by VPC ID. Multiple VPC IDs can be specified.
    **Range**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVpcPeeringInfos/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVpcPeeringInfos/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "status": "value",
    "tenant_id": "value",
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVpcPeeringInfos/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  peering_infos.[N].id
    string    VPC peering connection ID
  peering_infos.[N].name
    string    VPC peering connection name.
    The value can contain 1 to 64 characters.
  peering_infos.[N].status
    string    VPC peering connection status.
    The value can be:
    - PENDING_ACCEPTANCE
    - REJECTED
    - EXPIRED
    - DELETED
    - ACTIVE
  peering_infos.[N].request_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peering_infos.[N].request_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peering_infos.[N].accept_vpc_info.vpc_id
    string    ID of the VPC at one end of the VPC peering connection
  peering_infos.[N].accept_vpc_info.tenant_id
    string    ID of the tenant that a VPC involved in the VPC peering connection belongs to.
    This parameter is mandatory if you create a VPC peering connection with a VPC of another tenant.
  peering_infos.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  peering_infos.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  peering_infos.[N].description
    string    VPC peering connection description
  peering_infos_links.[N].href
    string    API link
  peering_infos_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"peering_infos\": [\n    {\n      \"id\": \"195e6366-39b7-42ec-b7ce-4c8102bdfafd\",\n      \"name\": \"peering-81cf\",\n      \"status\": \"ACTIVE\",\n      \"description\": \"\",\n      \"request_vpc_info\": {\n        \"name\": \"vpc-1\",\n        \"vpc_id\": \"b2e0f0be-7454-48cf-a833-f46fe224b254\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"accept_vpc_info\": {\n        \"name\": \"vpc-2\",\n        \"vpc_id\": \"b61c74a1-aa59-4316-87d7-6366f7b48872\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"created_at\": 2019-11-22T03:56:14.000+00:00,\n      \"updated_at\": 2019-11-22T03:56:14.000+00:00,\n      \"total\": 2\n    },\n    {\n      \"id\": \"3049c814-1e39-4a74-a263-375c6fb1c12d\",\n      \"name\": \"peering-28ae\",\n      \"status\": \"ACTIVE\",\n      \"description\": \"\",\n      \"request_vpc_info\": {\n        \"name\": \"vpc-3\",\n        \"vpc_id\": \"db28e2f1-85c8-4135-a568-cb47e290d70e\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"accept_vpc_info\": {\n        \"name\": \"vpc-4\",\n        \"vpc_id\": \"b61c74a1-aa59-4316-87d7-6366f7b48872\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"created_at\": 2019-11-18T07:02:08.000+00:00,\n      \"updated_at\": 2019-11-18T07:02:08.000+00:00,\n      \"total\": 2\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
