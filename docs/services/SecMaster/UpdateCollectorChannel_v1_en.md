# UpdateCollectorChannel

This API is used to modify a collection channel.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    required    string    path    Collection channel ID.
  --workspace_id
    required    string    path    Workspace ID.
  --group_id
    required    string    body    UUID
  --parser_id
    required    string    body    UUID
  --title
    required    string    body    Related title.
  --action
    optional    string    body    **Definition**
    Node running status monitoring.
    - **START**: started
    - **STOP**: stopped
    - **REMOVE**: removed
    - **RESTART**: restarted
    - **REFRESH**: refreshed
    - **INSTALL**: being installed
    
    **Constraints**
    N/A
    **Range**
    - **START**
    - **STOP**
    - **REMOVE**
    - **RESTART**
    - **REFRESH**
    - **INSTALL**
    
    **Default Value**
    N/A
  --description
    optional    string    body    Description.
  --input.[N].connection_module_id
    optional    string    body    UUID
  --input.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --input.[N].fields.[N].name
    optional    string    body    Name.
  --input.[N].fields.[N].other
    optional    string    body    Other information.
  --input.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --input.[N].fields.[N].type
    optional    string    body    Type.
  --input.[N].fields.[N].value
    optional    string    body    Value.
  --input.[N].name
    optional    string    body    Name.
  --input.[N].template_id
    optional    string    body    UUID
  --nodes.[N].args.[N].key
    optional    string    body    Key.
  --nodes.[N].args.[N].value
    optional    string    body    Value.
  --nodes.[N].node_id
    optional    string    body    UUID
  --nodes.[N].node_status
    optional    string    body    **Definition**
    Node status.
    - **RUN**: running
    - **STOP**: stopped
    
    **Constraints**
    N/A
    **Range**
    - **RUN**
    - **STOP**
    
    **Default Value**
    N/A
  --output.[N].connection_module_id
    optional    string    body    UUID
  --output.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --output.[N].fields.[N].name
    optional    string    body    Name.
  --output.[N].fields.[N].other
    optional    string    body    Other information.
  --output.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --output.[N].fields.[N].type
    optional    string    body    Type.
  --output.[N].fields.[N].value
    optional    string    body    Value.
  --output.[N].name
    optional    string    body    Name.
  --output.[N].template_id
    optional    string    body    UUID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateCollectorChannel/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "START",
    "description": "description",
    "group_id": "00000000-0000-0000-0000-000000000000",
    "input": [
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
    "nodes": [
      {
        "args": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_status": "RUN"
      }
    ],
    "output": [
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
    "channel_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Created successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
