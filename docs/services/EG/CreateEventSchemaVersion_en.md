# CreateEventSchemaVersion

This API is used to create a custom event schema version. The version number is automatically generated in the background.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/schemas/{{schema_id}}/versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --schema_id
    required    string    path    ID of the event schema.
  --definition
    optional    string    body    Event schema content definition.
```

## Examples

```bash
hcloud EG CreateEventSchemaVersion --cli-profile=profileName --project_id=value --schema_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event schema version.
  schema_id
    string    ID of the event schema.
  version
    integer    Version number of the event schema.
  format
    string    Format of the event schema.
  created_time
    string    Time when the event schema is created.
  updated_time
    string    Time when the event schema is updated.
  definition
    string    Event schema content definition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2021-12-09 09:00:00",
  "definition": "{\"$schema\": \"http://json-schema.org/draft-06/schema#\",\"title\": \"fileUpload\",\"definitions\": {\"fileUpload\": {\"properties\": {\"fileName\": {\"type\": \"string\"},\"fileSize\": {\"type\": \"integer\"}},\"required\": [\"foo\",\"bar\"],\"type\": \"object\"}},\"properties\": {\"specversion\": {\"type\": \"string\"},\"id\": {\"type\": \"string\"},\"type\": {\"type\": \"string\"},\"source\": {\"type\": \"string\"},\"subject\": {\"type\": \"string\"},\"datacontenttype\": {\"type\": \"string\"},\"dataschema\": {\"type\": \"string\"},\"time\": {\"format\": \"date-time\",\"type\": \"string\"},\"data\": {\"$ref\": \"#/definitions/fileUpload\"}},\"required\": [\"id\",\"source\",\"time\",\"type\",\"specversion\"],\"type\": \"object\"}",
  "format": "OPENAPI_3_0",
  "id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
  "schema_id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
  "updated_time": "2021-12-09 09:00:00",
  "version": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
