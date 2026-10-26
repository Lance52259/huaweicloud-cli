# NeutronListRouters

This API is used to query all routers accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query operation. If the number of records exceeds 2000, the pagination marker will be returned. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/routers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --admin_state_up
    optional    boolean    query    Filter by router admin status. The value can be true or false.
  --id
    optional    string    query    Filter by router ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --status
    optional    string    query    Filter by router status. The value can be ACTIVE, DOWN, or ERROR.
  --tenant_id
    optional    string    query    Filter by project ID of a router.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListRouters/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListRouters/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "admin_state_up": true,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "status": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListRouters/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  routers.[N].admin_state_up
    boolean    Administrative state of the resource. The value can only be true.
    The value can be true or false.
    The value can only be true.
  routers.[N].external_gateway_info.enable_snat
    boolean    Whether to enable SNAT.
    The value can be true or false. The default value is false.
  routers.[N].external_gateway_info.network_id
    string    External network ID.
  routers.[N].id
    string    Router ID
  routers.[N].name
    string    Router name.
    The value can contain no more than 64 characters and only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    If the name is not left blank, the name must be unique.
  routers.[N].routes.[N].destination
    string    Rout destination.
    IP address range.
    Only the default route can be configured and its value can only be 0.0.0.0/0.
  routers.[N].routes.[N].nexthop
    string    Next hop IP address.
    IPv4 address.
    The next hop can only be set to IP addresses in the associated subnets.
  routers.[N].status
    string    Router status.
    The value can be ACTIVE, DOWN, or ERROE.
  routers.[N].tenant_id
    string    Project ID
  routers.[N].project_id
    string    Project ID
  routers.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  routers.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  routers_links.[N].href
    string    API link
  routers_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "routers": [
    {
      "admin_state_up": true,
      "created_at": "2018-01-01T00:00:00",
      "external_gateway_info": {
        "enable_snat": false,
        "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
      },
      "id": "04917194-0a9e-4bb6-893b-bd152c0d4072",
      "name": "vpc-zzz",
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "routes": [],
      "status": "ACTIVE",
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2018-01-01T00:00:00"
    },
    {
      "admin_state_up": true,
      "created_at": "2019-02-26T05:05:56",
      "external_gateway_info": {
        "enable_snat": false,
        "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
      },
      "id": "15c28d86-d2ba-4809-9ecc-c415bb62739a",
      "name": "vpc-0226",
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "routes": [
        {
          "destination": "0.0.0.0/0",
          "nexthop": "192.168.0.218"
        }
      ],
      "status": "ACTIVE",
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2019-02-26T05:05:57"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
