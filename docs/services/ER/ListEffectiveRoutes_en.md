# ListEffectiveRoutes

This API is used to query valid routes. Pagination query is supported.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/route-tables/{{route_table_id}}/routes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --route_table_id
    required    string    path    Route table ID
  --destination
    optional    array    query    Destination address of the route
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --resource_type
    optional    array    query    Attachment type:
    - **vpc**: VPC attachment
    - **vpn**: VPN gateway attachment
    - **vgw**: virtual gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect two enterprise routers from different regions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListEffectiveRoutes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListEffectiveRoutes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "route_table_id": "value"
  },
  "query": {
    "destination": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListEffectiveRoutes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  routes.[N].route_id
    string    Route ID
  routes.[N].destination
    string    Destination address of the route
  routes.[N].next_hops.[N].resource_id
    string    Attached resource ID
  routes.[N].next_hops.[N].resource_type
    string    Attachment type:
    - **vpc**: VPC attachment
    - **vpn**: VPN gateway attachment
    - **vgw**: virtual gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect two enterprise routers from different regions.
  routes.[N].next_hops.[N].attachment_id
    string    Attachment ID
  routes.[N].is_blackhole
    boolean    Whether the route is a blackhole route
  routes.[N].route_type
    string    Route type
  routes.[N].description
    string    Route description
  request_id
    string    Request ID
  page_info.next_marker
    string    Marker of the next page. If the value is empty, the resource is on the last page.
  page_info.current_count
    integer    Number of resources in the list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "routes": [
    {
      "destination": "192.168.0.0/16",
      "is_blackhole": false,
      "next_hops": [
        {
          "attachment_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
          "resource_id": "9c4ab06a-0ab4-4fad-93a8-f733f3a4433d",
          "resource_type": "vpc"
        }
      ],
      "route_id": "9b3b38a9-1c9d-4f01-9429-81af6b545289",
      "route_type": "static"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
