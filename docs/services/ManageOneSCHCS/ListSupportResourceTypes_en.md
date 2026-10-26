# ListSupportResourceTypes

Query the resource types supported by the metering system.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/resource-types`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language.
  --region_id
    required    string    query    Indicates the region ID.
  --limit
    optional    integer    query    Indicates the maximum number of records that can be displayed on each page. The value ranges from 1 to 100. When this parameter is not passed, the default response is 1000 records.
  --start
    optional    integer    query    Indicates the start position of a pagination query. The value ranges from 0 (default) to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListSupportResourceTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListSupportResourceTypes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "region_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListSupportResourceTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_types": [
    {
      "cloud_service_type_code": "",
      "region_id": "cn-global-137",
      "resource_type_code": "hws.resource.type.natgateway",
      "resource_type_name": "NAT Gateway",
      "service_id": "vpc"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
