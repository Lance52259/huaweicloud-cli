# ListDirectConnectLocations

This API is used to query all the Direct Connect locations in a region. The **marker** and **limit** parameters are used for pagination query. The two parameters take effect only when they are used together.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/direct-connect-locations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name
    optional    array    query    Specifies the resource name for querying instances. You can specify multiple names.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status
    optional    array    query    Specifies the status by which instances are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListDirectConnectLocations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListDirectConnectLocations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListDirectConnectLocations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  direct_connect_locations.[N].id
    string    Specifies the ID of the Direct Connect location.
  direct_connect_locations.[N].name
    string    Specifies the name of the Direct Connect location.
  direct_connect_locations.[N].region_id
    string    Specifies the region that the Direct Connect location belongs to.
  direct_connect_locations.[N].site_code
    string    Specifies the site code of the Direct Connect location.
  direct_connect_locations.[N].address.en_us
    string    English name.
  direct_connect_locations.[N].address.zh_cn
    string    Chinese Name
  direct_connect_locations.[N].locales.en_us
    string    Specifies the region name in English.
  direct_connect_locations.[N].locales.zh_cn
    string    Specifies the region name in Chinese.
  direct_connect_locations.[N].provider_list.[N].id
    string    Specifies the carrier ID.
  direct_connect_locations.[N].provider_list.[N].short_name
    string    Specifies the carrier name abbreviation.
  direct_connect_locations.[N].provider_list.[N].type
    string    Specifies the carrier type.
  direct_connect_locations.[N].provider_list.[N].provider_value.en_us
    string    Specifies the carrier name in English.
  direct_connect_locations.[N].provider_list.[N].provider_value.zh_cn
    string    Chinese name
  direct_connect_locations.[N].provider_list.[N].description
    string    Provides supplementary information about the carrier.
  direct_connect_locations.[N].public_border_group
    string    Specifies the public border group that the Direct Connect location belongs to.
  direct_connect_locations.[N].latitude
    string    Specifies the latitude of the Direct Connect location.
  direct_connect_locations.[N].longitude
    string    Specifies the longitude of the Direct Connect location.
  direct_connect_locations.[N].description
    string    Provides supplementary information about the Direct Connect location.
  direct_connect_locations.[N].created_time
    string    Specifies the time when the Direct Connect location was created.
  direct_connect_locations.[N].updated_time
    string    Specifies the time when the Direct Connect location was updated.
  direct_connect_locations.[N].available_port_speeds.[N]
    array<string>    Specifies available port types at the Direct Connect location.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "direct_connect_locations": [
    "string"
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "4ad3ef5a-5598-49ba-ab91-7c488cfe5723"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
