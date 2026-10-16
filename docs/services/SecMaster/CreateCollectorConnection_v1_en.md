# CreateCollectorConnection

This API is used to create a collection connection.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --name
    required    string    body    Tenant name.
  --template_id
    required    string    body    UUID
  --title
    required    string    body    Related title.
  --description
    optional    string    body    Description.
  --fields.[N].name
    optional    string    body    Name.
  --fields.[N].other
    optional    string    body    Other information.
  --fields.[N].template_field_id
    optional    string    body    UUID
  --fields.[N].title
    optional    string    body    Title.
  --fields.[N].type
    optional    string    body    Type.
  --fields.[N].value
    optional    string    body    Related value.
```

## Examples

1. Run `hcloud SecMaster CreateCollectorConnection/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateCollectorConnection/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "fields": [
      {
        "name": "value",
        "other": "value",
        "template_field_id": "value",
        "title": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "name": "value",
    "template_id": "value",
    "title": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateCollectorConnection/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "connection_id": "0e84831c-ffe2-4024-a364-4cba067b2077"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
