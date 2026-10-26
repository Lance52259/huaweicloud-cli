# ListPredefinedTags

Querying Predefined Tags (New).
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:" -X GET "https://{endpoint}/v1.0/predefine_tags?key=tagkey"

```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v1.0/predefine_tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --key
    optional    string    query    Key. Fuzzy search is supported. The value of this parameter is case insensitive. If the value contains non-URL-safe characters, it must be URL encoded.
  --limit
    optional    integer    query    Maximum number of resources to be queried. The value ranges from 0 to 1000. If this parameter is not specified, 10 is used by default. If it is set to 0, the number of query records is not limited.
  --marker
    optional    string    query    Paging location marker (index position). The query starts from the next piece of data indexed by this parameter. When querying the data on the first page, you do not need to specify this parameter. When querying the data on subsequent pages, set this parameter to the value in the response body returned by querying data of the previous page. If the value of tags returned is an empty list, the last page has been queried.
  --order_field
    optional    string    query    Sorting field. The value is case sensitive and can be update_time, key, or value. You can choose only one of the three values and query tags based on the value of order_method. The default value of order_field is update_time. If order_field is set to update_time, both key and value are listed in ascending order. If order_field is set to key, update_time is listed in descending order, and value is listed in ascending order. If order_field is set to value, update_time is listed in descending order, and key is listed in ascending order. If order_field is not specified, its default value update_time is taken. In this case, key and value are listed in ascending order.
  --order_method
    optional    string    query    Sorting method of the order_field parameter. The value is case sensitive and can be either asc (ascending order) or desc (descending order). The default value is desc.
  --value
    optional    string    query    Value. The value supports fuzzy search and is case insensitive. If the parameter contains non-URL-safe characters, it must be URL encoded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListPredefinedTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListPredefinedTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "key": "value",
    "limit": 1,
    "marker": "value",
    "order_field": "value",
    "order_method": "value",
    "value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListPredefinedTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "marker": "12",
  "tags": [
    {
      "key": "ENV1",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV1"
    },
    {
      "key": "ENV2",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV2"
    }
  ],
  "total_count": 13
}
```

## Common Error Codes

No built-in error code data for this service.
