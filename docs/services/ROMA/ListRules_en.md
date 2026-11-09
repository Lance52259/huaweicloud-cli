# ListRules

This API is used to query rules.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    optional    string    query    Application ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --name
    optional    string    query    Rule name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].app_id
    string    Application ID.
  items.[N].app_name
    string    Application name.
  items.[N].created_datetime
    integer    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  items.[N].created_user.user_id
    string    User ID (reserved).
  items.[N].created_user.user_name
    string    Username.
  items.[N].data_parsing_status
    integer    Data parsing status. If status is set to 0, this parameter is mandatory and must be set to 0 (indicating that data parsing is enabled) or 1 (indicating that data parsing is disabled).
  items.[N].description
    string    Description.
  items.[N].last_updated_datetime
    integer    Last modification time (timestamp, in milliseconds). The UTC time zone is used.
  items.[N].last_updated_user.user_id
    string    User ID (reserved).
  items.[N].last_updated_user.user_name
    string    Username.
  items.[N].name
    string    Rule name, which is a string of 1 to 64 characters containing case-sensitive letters, digits, underscores (_), and hyphens (-).
  items.[N].permissions.[N]
    array<string>    Permission.
  items.[N].rule_express
    string    Complete rule expression.
  items.[N].rule_id
    integer    Rule ID.
  items.[N].sql_field
    string    SQL query field.
  items.[N].sql_where
    string    SQL query condition.
  items.[N].status
    integer    Rule status. The options are as follows: 0: enabled; 1: disabled.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "app_id": "a1503e51-46f7-4d23-8617-7cb2d28dde98",
      "app_name": "app-link",
      "created_datetime": 1607598152997,
      "created_user": {
        "user_id": null,
        "user_name": "user"
      },
      "data_parsing_status": 1,
      "description": null,
      "last_updated_datetime": 1607598152997,
      "last_updated_user": {
        "user_id": null,
        "user_name": "user"
      },
      "name": "rule",
      "permissions": [
        "read",
        "access",
        "delete",
        "modify"
      ],
      "rule_express": null,
      "rule_id": 702244,
      "sql_field": null,
      "sql_where": null,
      "status": 0
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-rule.query]. Parameter is [X-Auth-Token]. Processor is [header].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
