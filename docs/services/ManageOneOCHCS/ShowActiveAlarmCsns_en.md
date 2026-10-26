# ShowActiveAlarmCsns

This interface is used to query current alarms by an initial query to obtain the SN list.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99.95%|
|Availability|Tier3|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|1 tps|
|Throughput(small)|1 tps|
|Throughput(medium)|1 tps|
|Throughput(large)|1 tps|
|TP50 request delay|10000 ms|
|TP99.9 request delay|20000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/fault/v1/current-alarms/csns`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dataType
    optional    string    body    This parameter is mandatory only for the POST method of /fmdata/v1/alarms. The value can be current (query current alarms), history (query historical alarms), shielded (query masked alarms), or event (query events).
  --query.expression
    optional    string    body    Logical expression of conditions. The expression consists of the following: and, or, not, parentheses, and name of QFilterElement. Currently, only the and relationship is supported. If this tag does not exist, all condition elements are in the and relationship by default.
  --query.filters.[N].field
    optional    string    body    Field name corresponding to a condition
  --query.filters.[N].name
    optional    string    body    Filter name, which uniquely identifies a filter condition
  --query.filters.[N].operator
    optional    string    body    Condition operator. The following operators are supported: "=" (equal to), "<" (less than), "<=" (less than or equal to), ">" (greater than), ">=" (greater than or equal to), "!=" (not equal to), "in" (belongs to a set), "like" (contains a character string), and "between" (between two digits).
  --query.filters.[N].values.[N]
    optional    array<string>    body    Condition value
  --size
    optional    integer    body    Maximum number of records in the result set. The first N records are returned based on the sorting criteria. If this parameter is not set or is not a positive integer, all records are queried. The maximum number of records in the result set cannot exceed 20,000.
  --sort.[N].field
    optional    string    body    Sorting field
  --sort.[N].order
    optional    string    body    Ascending or descending order. ASC indicates the ascending order, and DESC indicates the descending order.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowActiveAlarmCsns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActiveAlarmCsns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dataType": "value",
    "query": {
      "expression": "value",
      "filters": [
        {
          "field": "value",
          "name": "value",
          "operator": "value",
          "values": [
            {}
          ]
        }
      ]
    },
    "size": 1,
    "sort": [
      {
        "field": "value",
        "order": "value"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowActiveAlarmCsns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "csns": [
    80583601,
    80583507,
    80583485,
    80583467,
    80583445,
    80582758,
    80575462,
    80574107,
    80560211,
    80539685
  ],
  "sizeExceeded": true
}
```

## Common Error Codes

No built-in error code data for this service.
