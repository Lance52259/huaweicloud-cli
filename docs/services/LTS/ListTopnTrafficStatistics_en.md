# ListTopnTrafficStatistics

Collect statistics on the traffic of top N log groups or log streams.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/topn-traffic-statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    body    End timestamp, in milliseconds.
  --filter.{*}
    required    string    body    Filter condition: {"log_group_id": "xxxxxx"} filter, which is a map structure. The key is a filter attribute, and the value is an attribute value. Fuzzy match is not supported.
  --is_desc
    required    boolean    body    Descending true/false
  --resource_type
    required    string    body    Resource type. The value can be log_group, log_stream, or tenant.
  --search_list.[N]
    required    array<string>    body    Query data type. The string array can be configured with multiple types and can be selected only from index/write/storage/basicTransfer/seniorTransfer/coldStorage.
  --sort_by
    required    string    body    Sorting basis. The value can be index, write, or storage,basicTransfer,seniorTransfer,coldStorage. The value must exist in search_list.
  --start_time
    required    integer    body    Start timestamp, in milliseconds. A maximum of 30 days can be queried.
  --topn
    required    integer    body    Number of data records before query. The value ranges from 1 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListTopnTrafficStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListTopnTrafficStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1,
    "filter": {
      "{*}": "value"
    },
    "is_desc": true,
    "resource_type": "value",
    "search_list": [
      {}
    ],
    "sort_by": "value",
    "start_time": 1,
    "topn": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListTopnTrafficStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "index_traffic": 0,
      "log_stream_id": "6fd93d47-7630-4284-a622-311d0082f6bb",
      "log_stream_name": "cmdb-cce-cluster",
      "storage": 59810657587,
      "write_traffic": 0
    },
    {
      "index_traffic": 0,
      "log_stream_id": "504ec3dd-ac28-4783-babb-22a49f36afe3",
      "log_stream_name": "CMSkaifatest",
      "storage": 20033606015,
      "write_traffic": 0
    },
    {
      "index_traffic": 6825703991,
      "log_stream_id": "a14dacb0-5a13-43a8-89a3-ea5424d95133",
      "log_stream_name": "ELB",
      "storage": 15659303771,
      "write_traffic": 1365140798.2
    },
    {
      "index_traffic": 302172889,
      "log_stream_id": "25fe7494-7395-438e-8340-647613673ffa",
      "log_stream_name": "LTStest-916-statefulset",
      "storage": 316552589,
      "write_traffic": 60434577.8
    },
    {
      "index_traffic": 0,
      "log_stream_id": "956586fc-b828-44be-8672-0a323962a8fa",
      "log_stream_name": "mongodb_slow",
      "storage": 0,
      "write_traffic": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "LTS.0208",
  "errorMessage": "The log stream does not existed"
}
```
### Error response example (HTTP 500)

```json
{
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
