# ListSqlJobTemplates

This API is used to view all SQL templates saved by a user.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/sqls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyword
    optional    string    query    Name of the SQL template you want to view.
```

## Examples

```bash
hcloud DLI ListSqlJobTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successful.
  message
    string    System prompt. If execution succeeds, the message may be left blank. If the execution fails, the cause of the failure is displayed.
  sql_count
    integer    Total number of SQL templates.
  sqls.[N].description
    string    Description of the SQL template.
  sqls.[N].group
    string    Group name.
  sqls.[N].owner
    string    Creator of the SQL template.
  sqls.[N].sql
    string    SQL template text.
  sqls.[N].sql_id
    string    SQL template ID.
  sqls.[N].sql_name
    string    Name of a SQL template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string",
  "sql_count": 0,
  "sqls": [
    {
      "description": "string",
      "group": "string",
      "owner": "string",
      "sql": "string",
      "sql_id": "string",
      "sql_name": "string"
    }
  ]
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
