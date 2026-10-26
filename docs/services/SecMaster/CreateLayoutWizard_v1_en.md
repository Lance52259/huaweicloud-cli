# CreateLayoutWizard

This API is used to create a layout.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/{{layout_id}}/wizards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --layout_id
    required    string    path    Layout ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --binding_button.[N].button_id
    optional    string    body    Button ID.
  --binding_button.[N].button_name
    optional    string    body    Button name.
  --boa_version
    optional    string    body    BOA base version.
  --description
    optional    string    body    Description.
  --id
    optional    string    body    Layout ID.
  --is_binding
    optional    boolean    body    Whether the button has been associated.
  --layout_id
    optional    string    body    Layout ID.
  --name
    optional    string    body    Layout name.
  --project_id
    optional    string    body    Tenant ID.
  --wizard_json
    optional    string    body    Layout page information.
  --workspace_id
    optional    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateLayoutWizard/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateLayoutWizard/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binding_button": [
      {
        "button_id": "value",
        "button_name": "value"
      }
    ],
    "boa_version": "value",
    "description": "value",
    "id": "value",
    "is_binding": true,
    "layout_id": "value",
    "name": "value",
    "project_id": "value",
    "wizard_json": "value",
    "workspace_id": "value"
  },
  "path": {
    "layout_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateLayoutWizard/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  request_id
    string    Request ID.
  success
    boolean    Request result.
  data.create_time
    string    Creation time.
  data.creator_id
    string    Creator ID.
  data.description
    string    Description.
  data.en_description
    string    English description.
  data.id
    string    Layout ID.
  data.wizard_json
    string    Layout page information.
  data.name
    string    Layout name.
  data.en_name
    string    Name in English.
  data.update_time
    string    Update time.
  data.project_id
    string    Tenant ID.
  data.workspace_id
    string    Workspace ID.
  data.is_binding
    boolean    Whether the button has been associated.
  data.binding_button.[N].button_id
    string    Button ID.
  data.binding_button.[N].button_name
    string    Button name.
  data.is_built_in
    boolean    Whether the page is a system page.
  data.boa_version
    string    BOA base version.
  data.version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "boa_version": "v3",
    "create_time": "2025-06-30T20:01:25Z+0800",
    "creator_id": "system",
    "description": "domain",
    "en_description": "Built-in,Domain",
    "en_name": "Domain",
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_binding": true,
    "project_id": "25895222e8744afa985c93dab6341da6",
    "update_time": "2025-06-30T20:01:25Z+0800",
    "version": "25.2.0",
    "wizard_json": "test",
    "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
  },
  "message": "Error message",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
