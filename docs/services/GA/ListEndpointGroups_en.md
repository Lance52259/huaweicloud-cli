# ListEndpointGroups

This API is used to query endpoint groups.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/endpoint-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --listener_id
    optional    string    query    Specifies the listener ID.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
  --name
    optional    string    query    Specifies the resource name. The name can contain 0 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --status
    optional    string    query    Specifies the resource status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA ListEndpointGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListEndpointGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "listener_id": "value",
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA ListEndpointGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_groups": [
    {
      "created_at": "2019-01-08T01:21:37.151Z",
      "description": "endpoint-group description",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
      "listeners": [
        {
          "id": "1b11747a-b139-492f-9692-2df0b1c87193"
        }
      ],
      "name": "endpoint-group-name",
      "region_id": "ap-southeast-1",
      "status": "ACTIVE",
      "traffic_dial_percentage": 10,
      "updated_at": "2019-01-08T01:21:37.151Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "3a9f50bb-f041-4eac-a117-82472d8a0007"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
