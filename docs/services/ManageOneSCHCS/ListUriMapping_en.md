# ListUriMapping

Query the list of URI mappings

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/uri-mapping"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/uri-mapping`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --is_region_empty
    optional    string    query    Indicates whether to query data whose region ID is empty.
  --method
    optional    string    query    Query by method,The value is a string of 1 to 50 characters without < or >
  --page
    optional    integer    query    Indicates the number of pages during pagination query,1-999.
  --region_id
    optional    string    query    region Id.
  --service
    optional    string    query    Query by source service name.The value contains 1 to 255 characters. Only letters, digits, underscores (_), hyphens (-), and a single asterisk (*) are allowed.
  --size
    optional    integer    query    Indicates the maximum number of records displayed per page during pagination query.0-99,If this parameter is set to 0, full data is queried by default
  --target_service
    optional    string    query    Query by target service name,the contains 1 to 255 characters. Only letters, digits, underscores (_), hyphens (-), and a single asterisk (*) are allowed.
  --uri
    optional    string    query    Query by source address,the value contains 1 to 512 characters. Angle brackets (<>) are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUriMapping --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUriMapping --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "is_region_empty": "value",
    "method": "value",
    "page": 1,
    "region_id": "value",
    "service": "value",
    "size": 1,
    "target_service": "value",
    "uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListUriMapping --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "UriMappings": [
    {
      "id": "e5c9831cd3294eeda5ba3dd1a0460921",
      "method": "GET|POST|PUT|DELETE ",
      "mode": "FULL",
      "region_id:": "xx-xx-xxx",
      "service": "motaskcenterservice",
      "target_protocol": "https",
      "target_serivce": "en-motaskcenterservice",
      "target_uri": "/rest/task/v3.0/timerRequest/tasks",
      "uri": "/rest/task/v3.0/timerRequest/tasks",
      "var_pattern": ""
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
