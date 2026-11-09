# ListNetworkInstances

This API is used to query the network instance list.
Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/network-instances`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection_id
    optional    array    query    Cloud connection IDs.
  --description
    optional    array    query    Description. Multiple descriptions can be queried.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
  --instance_id
    optional    array    query    Network instance ID used for query.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name
    optional    array    query    The resource name used for query. Multiple names can be specified for query.
  --region_id
    optional    array    query    Region where network instances are deployed.
  --status
    optional    array    query    Network instance status.
    
    **ACTIVE**: Network instances are available.
  --type
    optional    array    query    Type used to query network instances.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListNetworkInstances/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListNetworkInstances/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "cloud_connection_id": [
      "b3983675-4c10-46b0-b451-ab2280b025d5"
    ],
    "description": [
      "name"
    ],
    "id": [
      "b30ce6acbc8f02d36b43175b950b0fc3"
    ],
    "instance_id": [
      "value1"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "region_id": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListNetworkInstances/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  network_instances.[N]
    array<string>    Network instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_instances": [
    {
      "cidrs": [
        "192.168.1.0/24"
      ],
      "cloud_connection_id": "XXX",
      "created_at": "2023-09-20T09:33:15Z",
      "description": "",
      "domain_id": "XXX",
      "id": "XXX",
      "instance_domain_id": "",
      "instance_id": "XXX",
      "name": "",
      "project_id": "XXX",
      "region_id": "region-abc",
      "status": "ACTIVE",
      "type": "vpc",
      "updated_at": "2023-09-20T09:33:16Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "b961d5fcda6b993b5b750f1b96e484e0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
