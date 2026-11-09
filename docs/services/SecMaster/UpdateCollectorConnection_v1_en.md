# UpdateCollectorConnection

This API is used to update a collection connection.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections/{{connection_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID.
  --workspace_id
    required    string    path    Workspace ID.
  --module_id
    required    string    body    UUID
  --name
    required    string    body    Tenant name.
  --template_id
    required    string    body    UUID
  --title
    required    string    body    Related title.
  --description
    optional    string    body    Description.
  --fields.[N].field_id
    optional    string    body    UUID
  --fields.[N].name
    optional    string    body    Tenant name.
  --fields.[N].template_field_id
    optional    string    body    UUID
  --fields.[N].title
    optional    string    body    Related title.
  --fields.[N].type
    optional    string    body    Data type of value.
  --fields.[N].value
    optional    string    body    Related value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateCollectorConnection/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCollectorConnection/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "fields": [
      {
        "field_id": "00000000-0000-0000-0000-000000000000",
        "name": "demo",
        "template_field_id": "00000000-0000-0000-0000-000000000000",
        "title": "Test Title",
        "type": "string",
        "value": "string"
      }
    ],
    "module_id": "00000000-0000-0000-0000-000000000000",
    "name": "demo",
    "template_id": "00000000-0000-0000-0000-000000000000",
    "title": "Test Title"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateCollectorConnection/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    UUID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "c46a23d5-5c16-4314-8ac9-0e89050c13ff"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
