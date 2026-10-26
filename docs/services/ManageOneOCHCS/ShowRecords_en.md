# ShowRecords

This interface is used to filter current alarms based on filter criteria and returns alarm information in batches based on the expected number of alarms and dimensions.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99.95%|
|Availability|Tier3|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|3 tps|
|Throughput(small)|3 tps|
|Throughput(medium)|3 tps|
|Throughput(large)|3 tps|
|TP50 request delay|10000 ms|
|TP99.9 request delay|20000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/fault/v1/current-alarms/scroll`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --fields.[N]
    optional    array<string>    body    Fields to be returned. The value is case-insensitive.
  --iterator
    optional    string    body    Iterator. This parameter does not need to be transferred for the first query. If iterator is returned in the query result, the alarm data is not completely traversed. If you want to continue the query from the last query position, you need to transfer the iterator returned last time.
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
    optional    integer    body    Expected maximum number of returned alarms.
  --sort.[N].field
    optional    string    body    Sorting field
  --sort.[N].order
    optional    string    body    Ascending or descending order. ASC indicates the ascending order, and DESC indicates the descending order.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fields": [
      {}
    ],
    "iterator": "value",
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
hcloud ManageOneOCHCS ShowRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
