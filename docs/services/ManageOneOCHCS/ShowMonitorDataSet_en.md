# ShowMonitorDataSet

Query details about a monitoring dataset.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/analysis/v3/monitor-datasets/{{dataSet}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dataSet
    required    string    path    Dataset name. For details, see the data set related to performance in ManageOne Data Set Description Document.
  --pageNo
    optional    integer    query    Number of pages. The value is an integer ranging from 1 to 1000. The default value is 1.
  --pageSize
    optional    integer    query    Number of records on each page. The value is an integer ranging from 1 to 1000. The default value is 100.
  --attributes.[N]
    required    array<string>    body    Attribute condition, which specifies the field to be returned. The value contains a maximum of 127 characters.
  --filters.attributes.[N].excludes.[N]
    optional    array<string>    body    Excluded dimension value. The value can contain a maximum of 20000 characters.
  --filters.attributes.[N].field
    optional    string    body    Field. For details, see dimension names in section "Dimensions" of ManageOne Dataset Description Document.
  --filters.attributes.[N].values.[N]
    optional    array<string>    body    Dimension value. The value can contain a maximum of 20000 characters.
  --metrics.[N].aggType
    optional    string    body    Aggregation type. The value can be sum, avg, min, max, or count. For details, see section "Indicators" in ManageOne Data Set Description.
  --metrics.[N].field
    optional    string    body    Metric field name. For details, see section "Indicators" in ManageOne Dataset Description Document.
  --metrics.[N].fieldAlias
    optional    string    body    Alias of a metric field name. This parameter is optional. If the alias is not empty, the alias is used as the key value in the returned query result. If the alias is empty, the metric field name is used as the key value. When multiple aggregation calculations are performed on the same metric in a query request (for example, the maximum, minimum, and average values are calculated for the CPU usage metric in a query request), the metric alias must be specified. This field is used only in APIs of V2.0.
  --options.topN.ascending
    optional    boolean    body    Whether to sort in ascending order. The value can be true or false.
  --options.topN.size
    optional    integer    body    Number of top N records to be queried. The value is an integer ranging from 1 to 1000. If the value of pageSize multiplied by pageNo is greater than or equal to top N, the value of pageNo cannot exceed the number of pages corresponding to top N.
  --options.topN.sortBy.aggType
    optional    string    body    Aggregation type. The value can be sum, avg, min, max, or count. For details, see section "Indicators" in ManageOne Data Set Description.
  --options.topN.sortBy.field
    optional    string    body    Metric field name. For details, see section "Indicators" in ManageOne Dataset Description Document.
  --options.topN.sortBy.fieldAlias
    optional    string    body    Alias of a metric field name. This parameter is optional. If the alias is not empty, the alias is used as the key value in the returned query result. If the alias is empty, the metric field name is used as the key value. When multiple aggregation calculations are performed on the same metric in a query request (for example, the maximum, minimum, and average values are calculated for the CPU usage metric in a query request), the metric alias must be specified. This field is used only in APIs of V2.0.
  --options.trend.granularity
    optional    string    body    Granularity. The value is in the format of Number + [m|d|h|M|y (indicating minute, day, hour, month, and year respectively)|auto].
  --timeRange.beginTime
    optional    integer    body    Start time. The start time and end time form a query time range. The value is in timestamp format.
  --timeRange.endTime
    optional    integer    body    End time, which is the date and time in the timestamp format.
  --timeRange.granularity
    optional    string    body    Granularity of the dataset to be queried. The value can be 1m (1 minute), 5m (5 minutes), 30m (30 minutes), 1h (1 hour), 1d (1 day), 1M (1 month), or auto. The query time range varies according to the granularity. This field is used only in APIs of V2.0.
  --timeRange.interval
    optional    string    body    Time span. The value is in the format of Number + [m|h|M|y (indicating minute, day, hour, month, and year respectively)|auto]. This field is used only in APIs of V2.0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowMonitorDataSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowMonitorDataSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attributes": [
      {}
    ],
    "filters": {
      "attributes": [
        {
          "excludes": [
            {}
          ],
          "field": "value",
          "values": [
            {}
          ]
        }
      ]
    },
    "metrics": [
      {
        "aggType": "value",
        "field": "value",
        "fieldAlias": "value"
      }
    ],
    "options": {
      "topN": {
        "ascending": true,
        "size": 1,
        "sortBy": {
          "aggType": "value",
          "field": "value",
          "fieldAlias": "value"
        }
      },
      "trend": {
        "granularity": "value"
      }
    },
    "timeRange": {
      "beginTime": 1,
      "endTime": 1,
      "granularity": "value",
      "interval": "value"
    }
  },
  "path": {
    "dataSet": "value"
  },
  "query": {
    "pageNo": 1,
    "pageSize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowMonitorDataSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "cpuUsage": 0.04124651373138089,
      "diskIoIn": 0,
      "memoryUsage": 100,
      "object.id": "17884C3276543519B992B0D2A10B5865",
      "object.name": "ecs-8547",
      "object.nativeId": "651407d4-2b15-4923-91e0-21a1873ad597"
    },
    {
      "cpuUsage": 0.041383155156616815,
      "diskIoIn": 0.00014361821647201266,
      "memoryUsage": 100,
      "object.id": "9E2A0B0F1E9131FE8CE9F273C783BEBB",
      "object.name": "vAPP-ecs-7663",
      "object.nativeId": "392b9faf-4e71-4483-9b4a-502bad5040f0"
    },
    {
      "cpuUsage": 0.04181414538134749,
      "diskIoIn": 0,
      "memoryUsage": 100,
      "object.id": "5FD33F09B00536F2B8B44F54979C8CD0",
      "object.name": "ecs-d2a4",
      "object.nativeId": "5e09d59d-9564-4a16-be86-171a510bf179"
    }
  ],
  "pageNo": 1,
  "pageSize": 5,
  "totalSize": 3
}
```

## Common Error Codes

No built-in error code data for this service.
