# UpdateLayoutWizards

This API is used to update a layout.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/wizards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --layout_wizard_update_pojo_list.[N].binding_button.[N].button_id
    optional    string    body    Button ID.
  --layout_wizard_update_pojo_list.[N].binding_button.[N].button_name
    optional    string    body    Button name.
  --layout_wizard_update_pojo_list.[N].boa_version
    optional    string    body    BOA base version.
  --layout_wizard_update_pojo_list.[N].create_time
    optional    string    body    Creation time.
  --layout_wizard_update_pojo_list.[N].creator_id
    optional    string    body    Creator ID.
  --layout_wizard_update_pojo_list.[N].description
    optional    string    body    Description.
  --layout_wizard_update_pojo_list.[N].id
    optional    string    body    Layout ID.
  --layout_wizard_update_pojo_list.[N].is_binding
    optional    boolean    body    Whether the button has been associated.
  --layout_wizard_update_pojo_list.[N].layout_id
    optional    string    body    Layout ID.
  --layout_wizard_update_pojo_list.[N].name
    optional    string    body    Layout name.
  --layout_wizard_update_pojo_list.[N].project_id
    optional    string    body    Tenant ID.
  --layout_wizard_update_pojo_list.[N].update_time
    optional    string    body    Update time.
  --layout_wizard_update_pojo_list.[N].wizard_json
    optional    string    body    Layout page information.
  --layout_wizard_update_pojo_list.[N].workspace_id
    optional    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateLayoutWizards/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateLayoutWizards/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "layout_wizard_update_pojo_list": [
      {
        "binding_button": [
          {
            "button_id": "value",
            "button_name": "value"
          }
        ],
        "boa_version": "value",
        "create_time": "value",
        "creator_id": "value",
        "description": "value",
        "id": "value",
        "is_binding": true,
        "layout_id": "value",
        "name": "value",
        "project_id": "value",
        "update_time": "value",
        "wizard_json": "value",
        "workspace_id": "value"
      }
    ]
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
hcloud SecMaster UpdateLayoutWizards/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  data.[N].create_time
    string    Creation time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].description
    string    Description.
  data.[N].en_description
    string    English description.
  data.[N].id
    string    Layout ID.
  data.[N].wizard_json
    string    Layout page information.
  data.[N].name
    string    Layout name.
  data.[N].en_name
    string    Name in English.
  data.[N].update_time
    string    Update time.
  data.[N].project_id
    string    Tenant ID.
  data.[N].workspace_id
    string    Workspace ID.
  data.[N].is_binding
    boolean    Whether the button has been associated.
  data.[N].binding_button.[N].button_id
    string    Button ID.
  data.[N].binding_button.[N].button_name
    string    Button name.
  data.[N].is_built_in
    boolean    Whether the page is a system page.
  data.[N].boa_version
    string    BOA base version.
  data.[N].version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "id": "7f058f3a-f954-4506-80ea-c60872000b1b",
      "name": "batchClose",
      "workspace_id": "7f058f3a-f954-4506-80ea-c60872000b1b"
    }
  ]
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
