# ShowSqlJobDefendRule

This API is used to obtain a single SQL job defend rule.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Unique ID of defend rule.
```

## Examples

```bash
hcloud DLI ShowSqlJobDefendRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  category
    string    Rule Status Type
  create_time
    integer    Creation timestamp.
  desc
    string    User rule description
  engine_rules
    object    Rule Details
  project_id
    string    Project ID, which is used for resource isolation.
  queue_names
    array    Queue name
  rule_id
    string    Rule type
  rule_name
    string    Rule name
  rule_uuid
    string    Unique rule ID
  sys_desc
    string    System rule description
  update_time
    integer    Update Timestamp
```

## Output Examples

### Successful response example (HTTP 201)

```json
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
