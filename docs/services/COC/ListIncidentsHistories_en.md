# ListIncidentsHistories

Query list of incident operation histories.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v2/incidents/{{incident_id}}/histories`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --incident_id
    required    string    path    Incident ticket Id.
  --condition
    optional    string    body    Expression (assembles complex expressions using operators like '()', '&', '|'. e.g., (filterName1 & filterName2) | filterName3. If empty, conditions in string_filters default to AND relationship)
  --count_filters.[N].filters.[N].field
    optional    string    body    Field name
  --count_filters.[N].filters.[N].group
    optional    string    body    Group
  --count_filters.[N].filters.[N].match_type
    optional    string    body    Matching method
  --count_filters.[N].filters.[N].name
    optional    string    body    Condition name
  --count_filters.[N].filters.[N].operator
    optional    string    body    Operators (in, like, startwith, endwith, =, !=, >, <, etc.)
  --count_filters.[N].filters.[N].priority_type
    optional    string    body    Priority handling method
  --count_filters.[N].filters.[N].values.[N]
    optional    array<object>    body    Search value
  --count_filters.[N].name
    optional    string    body    Filter name
  --fields.[N]
    optional    array<string>    body    Return fields
  --group_by_filter.field
    optional    string    body    Field name
  --group_by_filter.group
    optional    string    body    Group
  --group_by_filter.match_type
    optional    string    body    Matching method
  --group_by_filter.name
    optional    string    body    Condition name
  --group_by_filter.operator
    optional    string    body    Operators (in, like, startwith, endwith, =, !=, >, <, etc.)
  --group_by_filter.priority_type
    optional    string    body    Priority handling method
  --group_by_filter.values.[N]
    optional    array<object>    body    Search value
  --int_filters.[N].field
    optional    string    body    Field name
  --int_filters.[N].group
    optional    string    body    Group
  --int_filters.[N].match_type
    optional    string    body    Matching method
  --int_filters.[N].name
    optional    string    body    Condition name
  --int_filters.[N].operator
    optional    string    body    Operators (in, like, startwith, endwith, =, !=, >, <, etc.)
  --int_filters.[N].priority_type
    optional    string    body    Priority handling method
  --int_filters.[N].values.[N]
    optional    array<object>    body    Search value
  --sort_filter.field
    optional    string    body    Field name
  --sort_filter.group
    optional    string    body    Group
  --sort_filter.match_type
    optional    string    body    Matching method
  --sort_filter.name
    optional    string    body    Condition name
  --sort_filter.operator
    optional    string    body    Operators (in, like, startwith, endwith, =, !=, >, <, etc.)
  --sort_filter.priority_type
    optional    string    body    Priority handling method
  --sort_filter.values.[N]
    optional    array<object>    body    Search value
  --string_filters.[N].field
    optional    string    body    Field name
  --string_filters.[N].group
    optional    string    body    Group
  --string_filters.[N].match_type
    optional    string    body    Matching method
  --string_filters.[N].name
    optional    string    body    Condition name
  --string_filters.[N].operator
    optional    string    body    Operators (in, like, startwith, endwith, =, !=, >, <, etc.)
  --string_filters.[N].priority_type
    optional    string    body    Priority handling method
  --string_filters.[N].values.[N]
    optional    array<object>    body    Search value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListIncidentsHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListIncidentsHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": "value",
    "count_filters": [
      {
        "filters": [
          {
            "field": "value",
            "group": "value",
            "match_type": "value",
            "name": "value",
            "operator": "value",
            "priority_type": "value",
            "values": [
              {}
            ]
          }
        ],
        "name": "value"
      }
    ],
    "fields": [
      {}
    ],
    "group_by_filter": {
      "field": "value",
      "group": "value",
      "match_type": "value",
      "name": "value",
      "operator": "value",
      "priority_type": "value",
      "values": [
        {}
      ]
    },
    "int_filters": [
      {
        "field": "value",
        "group": "value",
        "match_type": "value",
        "name": "value",
        "operator": "value",
        "priority_type": "value",
        "values": [
          {}
        ]
      }
    ],
    "sort_filter": {
      "field": "value",
      "group": "value",
      "match_type": "value",
      "name": "value",
      "operator": "value",
      "priority_type": "value",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "value",
        "group": "value",
        "match_type": "value",
        "name": "value",
        "operator": "value",
        "priority_type": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "incident_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListIncidentsHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.total
    integer    total number
  data.info.[N].action
    string    action
  data.info.[N].action_name_zh
    string    Action Chinese name
  data.info.[N].action_name_en
    string    Action English name
  data.info.[N].operator
    string    Operator ID
  data.info.[N].status
    string    Current status
  data.info.[N].start_time
    string    Operation start time
  data.info.[N].stop_time
    string    Operation end time
  data.info.[N].comment
    string    Remarks/Notes
  data.info.[N].enum_data_list.[N].prop_id
    string    Matching attribute field
  data.info.[N].enum_data_list.[N].biz_id
    string    Field value
  data.info.[N].enum_data_list.[N].name_zh
    string    Chinese name
  data.info.[N].enum_data_list.[N].name_en
    string    English name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "info": 1000,
    "total": 100
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
