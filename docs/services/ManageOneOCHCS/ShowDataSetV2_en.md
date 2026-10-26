# ShowDataSetV2

Query dataset statistics (v2.0).

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/analysis/v2/datasets/{{dataSet}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dataSet
    required    string    path    Dataset name. For details, see ManageOne Dataset Description Document.
  --pageNo
    optional    integer    query    Number of pages. The value is an integer ranging from 1 to 1000. The default value is 1.
  --pageSize
    optional    integer    query    Page size. The value is an integer ranging from 1 to 1000. The default value is 100.
  --dimensions.[N].field
    required    string    body    Dimension field name. For details, see the Keyword column in section "Dimensions" of ManageOne Dataset Description Document.
  --dimensions.[N].index
    required    integer    body    Dimension sequence in which data is first searched. The value is an integer starting from 1 and increases in ascending order. The maximum value is 1000.
  --filters.dimensions.[N].field
    optional    string    body    -
  --filters.dimensions.[N].values.[N]
    optional    array<string>    body    -
  --filters.ranges.[N].fieldName
    optional    string    body    -
  --filters.ranges.[N].fieldValue
    optional    string    body    -
  --filters.ranges.[N].gt
    optional    string    body    -
  --filters.ranges.[N].gte
    optional    string    body    -
  --filters.ranges.[N].lt
    optional    string    body    -
  --filters.ranges.[N].lte
    optional    string    body    -
  --metrics.[N].aggType
    optional    string    body    Aggregation type. The value can be sum, avg, min, max, or count. For details, see section "Indicators" in ManageOne Data Set Description.
  --metrics.[N].field
    optional    string    body    Metric field name. For details, see section "Indicators" in ManageOne Dataset Description Document.
  --metrics.[N].fieldAlias
    optional    string    body    Alias of a metric field name. This parameter is optional. If the alias is not empty, the alias is used as the key value in the returned query result. If the alias is empty, the metric field name is used as the key value. When multiple aggregation calculations are performed on the same metric in a query request (for example, the maximum, minimum, and average values are calculated for the CPU usage metric in a query request), the metric alias must be specified. This field is used only in APIs of V2.0.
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

Run `hcloud ManageOneOCHCS ShowDataSetV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowDataSetV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dimensions": [
      {
        "field": "value",
        "index": 1
      }
    ],
    "filters": {
      "dimensions": [
        {
          "field": "value",
          "values": [
            {}
          ]
        }
      ],
      "ranges": [
        {
          "fieldName": "value",
          "fieldValue": "value",
          "gt": "value",
          "gte": "value",
          "lt": "value",
          "lte": "value"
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
hcloud ManageOneOCHCS ShowDataSetV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "azone": "D6671B03944330E3B2142F00800A7143",
      "cpuUsage": 3.4898023219081944,
      "diskIoOut": 2.265506626763383,
      "region": "5827121EF72E342BAFC63532DB7034C0",
      "time.month": 2,
      "time.weekday": 1
    },
    {
      "azone": "EF30ACBB90533B7BA239F34B8454763D",
      "cpuUsage": 0.005333333280351427,
      "diskIoOut": 0,
      "region": "5827121EF72E342BAFC63532DB7034C0",
      "time.month": 2,
      "time.weekday": 1
    }
  ],
  "pageNo": 1,
  "pageSize": 100,
  "totalSize": 2
}
```

## Common Error Codes

No built-in error code data for this service.
