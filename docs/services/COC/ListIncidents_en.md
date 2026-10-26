# ListIncidents

Query list of incident ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v2/incidents/list`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --condition
    optional    string    body    Expression (assembles complex expressions using operators like '()', '&', '|'. e.g., (filterName1 & filterName2) | filterName3. If empty, conditions in string_filters default to AND relationship)
  --contain_all
    optional    boolean    body    Whether to return all data
  --contain_sub_ticket
    optional    boolean    body    Whether to include subtickets
  --contain_total
    optional    boolean    body    Whether to return total count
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
  --page
    optional    integer    body    Current page
  --per_page
    optional    integer    body    Items per page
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
  --ticket_types.[N]
    optional    array<string>    body    Ticket type to search for
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListIncidents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListIncidents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": "value",
    "contain_all": true,
    "contain_sub_ticket": true,
    "contain_total": true,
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
    "page": 1,
    "per_page": 1,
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
    ],
    "ticket_types": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListIncidents --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Total count
  data.tickets.[N].current_cloud_service_id
    string    Cloud service
  data.tickets.[N].level_id
    string    Incident severity level
  data.tickets.[N].mtm_region
    string    Region
  data.tickets.[N].source_id
    string    Incident source
  data.tickets.[N].forward_rule_id
    string    Forward rule id
  data.tickets.[N].enterprise_project_id
    string    Enterprise application
  data.tickets.[N].mtm_type
    string    Incident category
  data.tickets.[N].title
    string    Incident title
  data.tickets.[N].description
    string    Incident description
  data.tickets.[N].ticket_id
    string    Incident ticket number
  data.tickets.[N].is_service_interrupt
    string    Whether service is interrupted
  data.tickets.[N].work_flow_status
    string    Process status
  data.tickets.[N].phase
    string    Stage
  data.tickets.[N].assignee
    string    Assignee
  data.tickets.[N].creator
    string    Creator
  data.tickets.[N].operator
    string    Creator
  data.tickets.[N].update_time
    string    Update time
  data.tickets.[N].create_time
    string    Creation time
  data.tickets.[N].start_time
    string    Fault start time
  data.tickets.[N].handle_time
    string    Last processing time
  data.tickets.[N].incident_ownership
    string    Incident ownership
  data.tickets.[N].enum_data_list.[N].prop_id
    string    Field KEY (identifies which field)
  data.tickets.[N].enum_data_list.[N].biz_id
    string    Enumeration KEY
  data.tickets.[N].enum_data_list.[N].name_zh
    string    Chinese name
  data.tickets.[N].enum_data_list.[N].name_en
    string    English name
  data.count_results.[N]
    array<integer>    Statistical results
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string",
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
