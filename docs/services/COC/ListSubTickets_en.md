# ListSubTickets

Search change order sub-orders

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/{{ticket_type}}/tickets/{{ticket_id}}/list-sub-tickets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_id
    required    string    path    Change ticket id
  --ticket_type
    required    string    path    Work order type
  --type
    required    string    query    Resource type
  --limit
    optional    integer    query    Number of items per page
  --marker
    optional    string    query    Last record of previous page data
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListSubTickets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListSubTickets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "ticket_id": "value",
    "ticket_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListSubTickets --cli-profile=profileName --cli-jsonInput=request.json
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
  data.tickets.[N]
    array<string>    Search results
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "tickets": [
      {
        "create_time": 1677674295413,
        "creator": "25819b46251b46218bf6ad238ddd860c",
        "domain_id": "xxx",
        "ep_id": 0,
        "hosting_id": "67ba03743cc5fe35782b8436",
        "id": "8d16c32b6f594f1fb18f977809a7ada3",
        "is_deleted": false,
        "main_ticket_id": "73763727-55c4-42cd-922c-0dd6db3ea236",
        "name": "cmdb-autoTest-0001",
        "operator": "25819b46251b46218bf6ad238ddd860c",
        "parent_ticket_id": "73763727-55c4-42cd-922c-0dd6db3ea236",
        "properties_json": "string",
        "provider": "ecs",
        "real_ticket_id": "ISU20250701162147017853726001",
        "region_id": "xxx",
        "resource_id": "07bb5906-abe7-452f-9666-5a99dab1aded",
        "tags_json": [
          {
            "\\\"key\\\":\\\"autotest_key\\\"": null,
            "\\\"value\\\":\\\"autotest_value\\\"": null
          }
        ],
        "target_type": "regions",
        "target_value": "xxx",
        "ticket_id": "12bcb0eb-971b-44a0-a74c-f7f9d6533aa9",
        "ticket_path": "73763727-55c4-42cd-922c-0dd6db3ea236:regions:xxx",
        "type": "cloudservers",
        "update_time": 1677674295413
      }
    ],
    "total": 0
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
