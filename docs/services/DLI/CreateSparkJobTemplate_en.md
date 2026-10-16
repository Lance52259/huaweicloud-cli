# CreateSparkJobTemplate

This API is used to create a job template.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --body
    required    string    body    Template content.
  --name
    required    string    body    Name
  --type
    required    string    body    Type. **SQL**: SQL template. **SPARK**: Spark template.
  --description
    optional    string    body    Supplementary information.
  --group
    optional    string    body    Group.
  --language
    optional    string    body    Language.
```

## Examples

1. Run `hcloud DLI CreateSparkJobTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateSparkJobTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "body": "value",
    "description": "value",
    "group": "value",
    "language": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateSparkJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string"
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
