# ListSqlSampleTemplates

This API is used to query all sample SQL templates.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/sqls/sample`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLI ListSqlSampleTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successfully executed. Value **true** indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  sqlCount
    integer    Number of sample templates.
  sqls
    array    Sample template information.
  sqls.description
    string    Sample template description.
  sqls.group
    string    Sample template group.
  sqls.lang
    string    Language.
  sqls.name
    string    Name of a sample template.
  sqls.sql
    string    Sample template content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string",
  "sqlCount": 0,
  "sqls": [
    {
      "description": "string",
      "group": "string",
      "lang": "string",
      "name": "string",
      "sql": "string"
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
