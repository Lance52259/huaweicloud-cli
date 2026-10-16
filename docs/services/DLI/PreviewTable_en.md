# PreviewTable

This API is used to preview the first ten rows of a table.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/preview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Name of the database where the table to be previewed resides.
  --table_name
    required    string    path    Name of the table to be previewed.
  --mode
    optional    string    query    Mode of previewing a table . The value can be SYNC and ASYNC. The default value is SYNC.
```

## Examples

```bash
hcloud DLI PreviewTable --cli-profile=profileName --project_id=value --database_name=value --table_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  rows
    array    Table content to be previewed.
  schema
    array    Column name and type of a table.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "message",
  "rows": [
    {}
  ],
  "schema": [
    {}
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
