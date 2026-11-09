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
            "button_id": "123",
            "button_name": "test"
          }
        ],
        "boa_version": "V3",
        "create_time": "2021-01-30T23:00:00Z+0800",
        "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "description": "information",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "is_binding": true,
        "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca620",
        "name": "MyXXX",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "update_time": "2021-01-30T23:00:00Z+0800",
        "wizard_json": "{\"items\":[{\"business_id\":\"db9d9381-bf87-40d5-9e83-ae262842cc25\",\"business_type\":\"dataclass\",\"case_sensitived\":false,\"cloud_pack\":\"\",\"cloud_system\":\"\",\"create_time\":\"2021-09-14T17:00:45Z+0800\",\"default_value\":\"\",\"description\":\"\",\"display_type\":\"button\",\"extra_json\":\"{\\\"style\\\":{\\\"id\\\":\\\"Process\\\",\\\"label\\\":\\\"test\\\"},\\\"method\\\":{\\\"approve_role\\\":\\\"SOC_SOAR_Checker\\\",\\\"create_time\\\":\\\"2021-09-14T16:47:27Z+0800\\\",\\\"creator_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"dataclass_id\\\":\\\"db9d9381-bf87-40d5-9e83-ae262842cc25\\\",\\\"dataclass_name\\\":\\\"PyHttpTest\\\",\\\"description\\\":\\\"\\\",\\\"edit_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"enabled\\\":true,\\\"favorite\\\":{\\\"id\\\":\\\"\\\",\\\"parent_id\\\":\\\"\\\",\\\"sort_order\\\":0,\\\"type\\\":null},\\\"id\\\":\\\"efc24955-622d-4c29-9200-3e6fede82634\\\",\\\"name\\\":\\\"PYHTTPFLOW\\\",\\\"owner_id\\\":\\\"\\\",\\\"project_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"update_time\\\":\\\"2021-09-14T17:00:07Z+0800\\\",\\\"use_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"version\\\":\\\"v1\\\",\\\"version_id\\\":\\\"a0610bd3-345f-48be-86de-1d515e2f4c84\\\",\\\"workspace_id\\\":\\\"85929f39-a8ae-4cb0-84e8-1c372c81dd23\\\"},\\\"inputParams\\\":[],\\\"outputParams\\\":[]}\",\"field_key\":\"but\",\"field_name\":\"button\",\"field_tooltip\":\"\",\"field_type\":\"Any\",\"id\":\"3bf72d2a-c150-4573-967a-cd5fb592dc44\",\"iu_type\":null,\"json_schema\":\"\",\"name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2021-09-14T17:00:45Z+0800\",\"used_by\":\"dataclass\",\"visible\":true,\"typeName\":\"test\",\"elementId\":\"layout_canvas_element_0\",\"index\":0,\"startCol\":0,\"endCol\":2,\"height\":1}]}",
        "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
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
