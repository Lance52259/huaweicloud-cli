# ListStorageTypes

This API is used to query the supported storage types, including purchase increments.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/storage-types`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --name
    optional    string    query    Storage type.
  --zone_code
    optional    string    query    Area code
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListStorageTypes/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListStorageTypes/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "zone_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListStorageTypes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Number of records on the current page
  page_info.next_marker
    string    Next page marker
  storage_types
    array    Storage type list.
  storage_types.expand_capacity_step
    integer    Purchase increments. If the value is **0**, only the capacity in **gears** can be purchased.
  storage_types.id
    string    Storage type ID. The value is in UUID format.
  storage_types.name
    string    The storage type for sale.
  storage_types.supported_capacities
    array    Fixed purchase capacity. If this parameter is left blank, the capacity is purchased by purchase increment.
  storage_types.zone_code
    string    Area code, which indicates that devices can be purchased and deployed in this area.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "storage_types": [
    {
      "expand_capacity_step": 0,
      "id": "string",
      "name": "string",
      "supported_capacities": [
        0
      ],
      "zone_code": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
