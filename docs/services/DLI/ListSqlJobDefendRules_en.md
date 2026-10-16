# ListSqlJobDefendRules

This API is used to obtain SQL job defend rules in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DLI ListSqlJobDefendRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListSqlJobDefendRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DLI ListSqlJobDefendRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  rules
    array    User-defined rule information
  rules.category
    string    Rule Status Type
  rules.create_time
    integer    Creation timestamp.
  rules.desc
    string    User rule description
  rules.engine_rules
    object    Rule Details
  rules.project_id
    string    Project ID, which is used for resource isolation.
  rules.queue_names
    array    Queue name
  rules.rule_id
    string    Rule type
  rules.rule_name
    string    Rule name
  rules.rule_uuid
    string    Unique rule ID
  rules.sys_desc
    string    System rule description
  rules.update_time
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
