# ListCloudConnections

This API is used to query the cloud connection list.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connections`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --description
    optional    array    query    Description. Multiple descriptions can be queried.
  --enterprise_project_id
    optional    array    query    Enterprise project IDs.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name
    optional    array    query    The resource name used for query. Multiple names can be specified for query.
  --status
    optional    array    query    Cloud connection status.
    
    **ACTIVE**: Cloud connections are available.
  --type
    optional    array    query    Network instance type for filtering cloud connections.
  --used_scene
    optional    array    query    Searching for cloud connections by application scenario
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCloudConnections/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnections/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "description": [
      "name"
    ],
    "enterprise_project_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "id": [
      "b30ce6acbc8f02d36b43175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "used_scene": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCloudConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  cloud_connections.[N]
    array<string>    Cloud connection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_connections": [
    {
      "admin_state_up": true,
      "bandwidth_package_number": 0,
      "created_at": "2023-09-20T08:28:28Z",
      "description": "cloud-connection description",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "XXX",
      "inter_region_bandwidth_number": 0,
      "name": "cloud-connection name",
      "network_instance_number": 0,
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2023-09-20T08:28:28Z",
      "used_scene": "vpc"
    }
  ],
  "page_info": {
    "current_count": 30,
    "previous_marker": "XXX"
  },
  "request_id": "ab44eb7776995d84a7580fe6a7bd7629"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
