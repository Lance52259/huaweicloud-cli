# ListCloudConnectionRoutes

This API is used to query the list of cloud connection routes.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connection-routes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection_id.[N]
    optional    array<string>    query    Cloud connection IDs.
  --id
    optional    string    query    IDs used for queries.
  --instance_id.[N]
    optional    array<string>    query    Network instance ID used to query the list of cloud connection routes.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --region_id
    optional    string    query    Region ID used to query the list of cloud connection routes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCloudConnectionRoutes/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionRoutes/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_connection_id.[N]": [
      "value1"
    ],
    "id": "value",
    "instance_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "region_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCloudConnectionRoutes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_connection_routes": [
    {
      "cloud_connection_id": "XXX",
      "destination": "192.168.1.0/24",
      "domain_id": "XXX",
      "id": "XXX",
      "instance_id": "XXX",
      "project_id": "XXX",
      "region_id": "region-abc",
      "type": "vpc"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
