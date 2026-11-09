# ListCocTicketOperationHistories

ListCocTicketOperationHistories Obtain event ticket history.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/{{ticket_type}}/list-histories`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_type
    required    string    path    Work Order Type:incident,issues_mgmt
  --sort_filter.field
    optional    string    body    field name.
  --sort_filter.name
    optional    string    body    condition name
  --sort_filter.operator
    optional    string    body    operator in/like/startwith/endwith/=/! = / > / < etc.
  --sort_filter.values.[N]
    optional    array<string>    body    search value
  --string_filters.[N].field
    optional    string    body    field name.
  --string_filters.[N].name
    optional    string    body    condition name
  --string_filters.[N].operator
    optional    string    body    operator in/like/startwith/endwith/=/! = / > / < etc.
  --string_filters.[N].values.[N]
    optional    array<string>    body    search value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListCocTicketOperationHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListCocTicketOperationHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sort_filter": {
      "field": "title",
      "name": "title_like",
      "operator": "in",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "title",
        "name": "title_like",
        "operator": "in",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListCocTicketOperationHistories --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Total number of records.
  data.info.[N]
    array<string>    Search result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "info": [
      {
        "action": "update_level",
        "action_id": "op000001",
        "action_name_en": "update level",
        "action_name_zh": "upgrade and downgrade",
        "action_template_en": "update to P4 from P3",
        "action_template_zh": "string",
        "comment": "ok",
        "enum_data_list": [
          {
            "biz_id": "xx",
            "is_deleted": "xx",
            "match_type": "xx",
            "model_id": "xx",
            "name_en": "xx",
            "name_zh": "xx",
            "prop_id": "xx",
            "real_ticket_id": "xx",
            "ticket_id": "xx",
            "user_name": "xx"
          }
        ],
        "final_sub_action": "reject",
        "id": "111",
        "is_deteted": true,
        "operator": "xxxxxx01",
        "start_time": "167000000",
        "status": "solving",
        "stop_time": "167000000",
        "sub_action": "reject",
        "target_type": "GOMSC000001",
        "target_value": "GOMSC000001",
        "ticket_id": "GOMSC000001",
        "update_time": "167000000"
      }
    ],
    "total": 0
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
