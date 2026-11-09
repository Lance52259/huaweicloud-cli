# CreateCollectorParser

This API is used to create a collection parser.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --title
    required    string    body    Related title.
  --description
    optional    string    body    Description.
  --modules.[N].connection_module_id
    optional    string    body    UUID
  --modules.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --modules.[N].fields.[N].name
    optional    string    body    Name.
  --modules.[N].fields.[N].other
    optional    string    body    Other information.
  --modules.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --modules.[N].fields.[N].type
    optional    string    body    Type.
  --modules.[N].fields.[N].value
    optional    string    body    Value.
  --modules.[N].name
    optional    string    body    Name.
  --modules.[N].template_id
    optional    string    body    UUID
  --parser_id
    optional    string    body    UUID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateCollectorParser/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateCollectorParser/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "modules": [
      {
        "connection_module_id": "00000000-0000-0000-0000-000000000000",
        "fields": [
          {
            "connection_module_id": "00000000-0000-0000-0000-000000000000",
            "name": "string",
            "other": "string",
            "template_field_id": "00000000-0000-0000-0000-000000000000",
            "type": "string",
            "value": "string"
          }
        ],
        "name": "string",
        "template_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "parser_id": "00000000-0000-0000-0000-000000000000",
    "title": "Test Title"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateCollectorParser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  parser_id
    string    UUID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "parser_id": "adca0d1b-9b4a-4543-9918-026455cf8825"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
