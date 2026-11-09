# ListLogItems

This API is used to query logs by different dimensions, such as by cluster, IP address, or application. Pagination queries are supported.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/als/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    Log API call mode. When the value is querylogs, this API is used to query logs.
  --category
    required    string    body    Log type. Values: app_log: application log. node_log: node log.custom_log: log in a custom path.
  --endTime
    required    integer    body    End time of the query (UTC, in ms).
  --searchKey.clusterId
    required    string    body    CCE cluster ID.
  --startTime
    required    integer    body    Start time of the query (UTC, in ms).
  --hideSyslog
    optional    integer    body    Whether to hide system logs during log queries. 0: Hide system logs. 1: Show system logs.
  --isDesc
    optional    boolean    body    Whether to query logs based on lineNum in ascending or descending order.
    true: lineNum in descending order (from the latest time to the earliest time)
    false: lineNum in ascending order (from the earliest time to the latest time)
  --keyWord
    optional    string    body    Keyword for search.
    1. Exact search by keyword is supported. A keyword is between two adjacent delimiters.
    2. Fuzzy search by keyword is supported. Example: RROR, ERRO?, *ROR*, ERR*, or ER*OR.
    3. Exact search by phrase is supported. Example: Start to refresh alm Statistic.
    4. Search using AND (&&) or OR (||) is supported. Example: query&&logs or query||logs.
    Note:
    Default delimiters:
    , '";=()[]{}@&<>/:\n\t\r
  --lineNum
    optional    string    body    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
  --pageSize/size
    optional    string    body    Number of logs queried each time. Default value: 5000. Recommended value: 100.
    For the first query, pageSize is used. For subsequent pagination queries, size is used.
  --searchKey.appName
    optional    string    body    Application name.
  --searchKey.hostIP
    optional    string    body    IP address of the VM where logs are located.
  --searchKey.nameSpace
    optional    string    body    CCE cluster namespace.
  --searchKey.pathFile
    optional    string    body    Log file name.
  --searchKey.podName
    optional    string    body    Container instance name.
  --type
    optional    string    body    Pagination query. This parameter is not required for the first query, but is required for subsequent pagination queries.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListLogItems/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListLogItems/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "string",
    "endTime": 0,
    "hideSyslog": 0,
    "isDesc": true,
    "keyWord": "string",
    "lineNum": "string",
    "pageSize/size": "string",
    "searchKey": {
      "appName": "string",
      "clusterId": "string",
      "hostIP": "string",
      "nameSpace": "string",
      "pathFile": "string",
      "podName": "string"
    },
    "startTime": 0,
    "type": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListLogItems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errorCode
    string    Response code. SVCSTG_AMS_2000000: Success response.
  errorMessage
    string    Response message.
  result
    string    Metadata, including results and the total number of returned records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG.ALS.200.200",
  "errorMessage": "Query data success",
  "result": [
    {
      "data": [
        {
          "appName": "axxs0712",
          "category": "apx",
          "clusterId": "c6xxxx7c-54cd-11e8-8055-025xxx1e40",
          "collectTime": 153900000983,
          "containerName": "contsssner-0",
          "hostIP": "1xx.xxx.0.1xxx",
          "hostId": "c11xxxxx11-0000b-4925-bef4-d0xxxx9b0",
          "hostName": "1x2.168.0.xxx",
          "lineNum": "1xxx23xxxxxx2VW5xxxxxx0ZWdlcg==",
          "logContent": "warn:2018/10/09 06:57:01 helloworld.go:108: the main processis running now.",
          "logContentSize": null,
          "loghash": "4xxxxx0d40a83c17f262540xxxxxxxxfeaa30eb",
          "nameSpace": "default",
          "pathFile": "/xxx/xxx/xxx/xxx/xxx/xxx.trxe",
          "podName": "axxx12-7xxf884-qxxwp",
          "serviceID": ""
        }
      ],
      "total": 5000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
