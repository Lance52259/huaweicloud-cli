# CreateLayout

This API is used to create a layout.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts`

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
  --name
    required    string    body    Layout name.
  --used_by
    required    string    body    Services that use the template (**DATACLASS**, **AOP_WORKFLOW**, **SECURITY_REPORT**, **DASHBOARD**) and the corresponding fields.
  --binding_code
    optional    string    body    Data class name (business_code). This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  --binding_id
    optional    string    body    Data class ID or workflow ID. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  --boa_version
    optional    string    body    BOA base version.
  --cloud_pack_id
    optional    string    body    Subscription ID.
  --cloud_pack_name
    optional    string    body    Subscription package name.
  --cloud_pack_version
    optional    string    body    Subscription package version.
  --create_time
    optional    string    body    Creation time.
  --creator_name
    optional    string    body    Creator.
  --description
    optional    string    body    Description.
  --domain_id
    optional    string    body    User ID.
  --fields_sum
    optional    integer    body    Total number of fields. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  --is_built_in
    optional    boolean    body    Built-in or not. **true**: Built-in; **false**: Custom.
  --layout_json
    optional    object    body    Layout information.
  --layout_type
    optional    string    body    Layout type. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  --region_id
    optional    string    body    Region ID.
  --sections_sum
    optional    integer    body    Total number of system indicators.
  --tabs_sum
    optional    integer    body    Total number of custom indicators.
  --thumbnail
    optional    string    body    Template thumbnail. This parameter cannot be empty when the layout is a template.
  --wizards_sum
    optional    integer    body    Total number of pages. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateLayout/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateLayout/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binding_code": "Alert",
    "binding_id": "db9d9381-bf87-40d5-9e83-ae262842cc25",
    "boa_version": "V3",
    "cloud_pack_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "cloud_pack_name": "name",
    "cloud_pack_version": "version",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_name": "name",
    "description": "layout",
    "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "fields_sum": 10,
    "is_built_in": false,
    "layout_json": {},
    "layout_type": "DETAIL",
    "name": "MyXXX",
    "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "sections_sum": 20,
    "tabs_sum": 20,
    "thumbnail": "xxxxxx",
    "used_by": "DATACLASS",
    "wizards_sum": 10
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
hcloud SecMaster CreateLayout/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.cloud_pack_id
    string    Subscription ID.
  data.cloud_pack_name
    string    Subscription package name.
  data.cloud_pack_version
    string    Subscription package version.
  data.is_built_in
    boolean    Built-in or not. **true**: Built-in; **false**: Custom.
  data.is_template
    boolean    Layout template.
  data.create_time
    string    Creation time.
  data.creator_id
    string    Creator ID.
  data.parent_id
    string    Parent layout ID.
  data.creator_name
    string    Creator name.
  data.description
    string    Description.
  data.en_description
    string    Description.
  data.id
    string    Subscription ID.
  data.name
    string    Name.
  data.en_name
    string    Name in English.
  data.layout_json
    string    Wizard ID list in the layout.
  data.project_id
    string    Tenant ID.
  data.update_time
    string    Update time.
  data.workspace_id
    string    Workspace ID.
  data.region_id
    string    Region ID.
  data.domain_id
    string    User ID.
  data.thumbnail
    string    Template thumbnail. This parameter cannot be empty when the layout is a template.
  data.used_by
    string    Services that use the template (**DATACLASS**, **AOP_WORKFLOW**, **SECURITY_REPORT**, **DASHBOARD**) and the corresponding fields.
  data.layout_cfg
    string    The parameter specifies which icon is used.
  data.layout_type
    string    Layout type. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.binding_id
    string    Data class ID or workflow ID. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.binding_name
    string    Data class name or workflow name. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.binding_code
    string    Data class name or workflow name. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.fields_sum
    integer    Total number of fields. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.wizards_sum
    integer    Total number of pages. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.sections_sum
    integer    Total number of system modules.
  data.modules_sum
    integer    Total number of system modules.
  data.tabs_sum
    integer    Total number of custom indicators.
  data.version
    string    SecMaster edition.
  data.boa_version
    string    BOA base version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "binding_code": "Indicator",
    "binding_id": "8e6e880c-caba-3511-88f6-545cc9f2a5bd",
    "binding_name": "Indicator",
    "boa_version": "v3",
    "create_time": "2025-06-30T20:01:25Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "description": "domain",
    "en_description": "Built-in layout, indicator management - Domain",
    "en_name": "Domain",
    "fields_sum": 17,
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_built_in": true,
    "is_template": false,
    "layout_cfg": "indicator",
    "layout_json": [
      "28f87ba3-1146-4179-9799-5b5dbeee37ef"
    ],
    "layout_type": "Detail",
    "modules_sum": 0,
    "name": "domain",
    "parent_id": "144d0a96-db2c-3140-8a2f-ec30d8cee6c9",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "sections_sum": 0,
    "tabs_sum": 0,
    "update_time": "2025-06-30T20:01:25Z+0800",
    "used_by": "DATACLASS",
    "wizards_sum": 1,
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
