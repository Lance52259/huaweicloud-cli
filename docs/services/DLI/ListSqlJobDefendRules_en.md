# ListSqlJobDefendRules

This API is used to obtain SQL job defend rules in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of single pages
  --offset
    optional    integer    query    Paging offset
  --queue_name
    optional    string    query    name of query
  --rule_name
    optional    string    query    name of rule
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListSqlJobDefendRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListSqlJobDefendRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "queue_name": "value",
    "rule_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListSqlJobDefendRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  rules.[N].category
    string    Rule Status Type
  rules.[N].create_time
    integer    Creation timestamp.
  rules.[N].desc
    string    User rule description
  rules.[N].engine_rules
    object    Rule Details
  rules.[N].project_id
    string    Project ID, which is used for resource isolation.
  rules.[N].queue_names.[N]
    array<string>    Queue name
  rules.[N].rule_id
    string    Rule type
  rules.[N].rule_name
    string    Rule name
  rules.[N].rule_uuid
    string    Unique rule ID
  rules.[N].sys_desc
    string    System rule description
  rules.[N].update_time
    integer    Update Timestamp
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "rules": [
    {
      "category": "static",
      "create_time": 0,
      "desc": "string",
      "engine_rules": {
        "hint": 10
      },
      "project_id": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
      "queue_names": [
        "string"
      ],
      "rule_id": "static_0001",
      "rule_name": "bigdata_queue",
      "rule_uuid": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
      "sys_desc": "string",
      "update_time": 0
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
