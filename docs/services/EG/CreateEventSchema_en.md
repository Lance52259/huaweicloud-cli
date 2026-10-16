# CreateEventSchema

This API is used to create a custom event schema.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/schemas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --compatibility
    required    string    body    Compatibility of the event schema.
  --definition
    required    string    body    Event schema content definition.
  --name
    required    string    body    Name of the event schema. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit.
  --description
    optional    string    body    Description of the event schema.
  --format
    optional    string    body    Schema content format.
```

## Examples

1. Run `hcloud EG CreateEventSchema --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG CreateEventSchema --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "compatibility": "value",
    "definition": "value",
    "description": "value",
    "format": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EG CreateEventSchema --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event schema.
  name
    string    Name of the event schema. The value must be unique under a tenant.
  description
    string    Description of the event schema.
  compatibility
    string    Compatibility of the event schema.
  provider_type
    string    Type of the event source provider, which can be OFFICIAL (official event source) or CUSTOM (custom event source).
  format
    string    Format of the event schema.
  number_of_versions
    integer    Number of event schema versions.
  created_time
    string    Time when the event schema is created.
  updated_time
    string    Time when the event schema is updated.
  version
    integer    Current version number of the event schema.
  definition
    string    Event schema content definition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compatibility": "NONE",
  "created_time": "2021-12-09 09:00:00",
  "definition": "{\"$schema\": \"http://json-schema.org/draft-06/schema#\",\"title\": \"fileUpload\",\"definitions\": {\"fileUpload\": {\"properties\": {\"fileName\": {\"type\": \"string\"},\"fileSize\": {\"type\": \"integer\"}},\"required\": [\"foo\",\"bar\"],\"type\": \"object\"}},\"properties\": {\"specversion\": {\"type\": \"string\"},\"id\": {\"type\": \"string\"},\"type\": {\"type\": \"string\"},\"source\": {\"type\": \"string\"},\"subject\": {\"type\": \"string\"},\"datacontenttype\": {\"type\": \"string\"},\"dataschema\": {\"type\": \"string\"},\"time\": {\"format\": \"date-time\",\"type\": \"string\"},\"data\": {\"$ref\": \"#/definitions/fileUpload\"}},\"required\": [\"id\",\"source\",\"time\",\"type\",\"specversion\"],\"type\": \"object\"}",
  "description": "Schema definition for a file upload event.",
  "format": "OPENAPI_3_0",
  "id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
  "name": "file.upload",
  "number_of_versions": 1,
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00",
  "version": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
