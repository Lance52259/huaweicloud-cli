# ListLayout

This API is used to query the layout list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/search`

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
  --binding_code
    optional    string    body    business_code of the data class selected for creating a layout.
  --from_date
    optional    string    body    Start time.
  --is_built_in
    optional    boolean    body    Whether to search for built-in layouts.
  --is_default
    optional    boolean    body    Whether to search for default layouts.
  --is_template
    optional    boolean    body    Whether to search for layout templates.
  --layout_type
    optional    string    body    Layout page type.
  --limit
    optional    integer    body    Number of records on each page.
  --name
    optional    string    body    Layout name.
  --offset
    optional    integer    body    Pagination.
  --search_txt
    optional    string    body    Keyword.
  --sort_dir
    optional    string    body    Sorting in ascending or descending order.
  --sort_key
    optional    string    body    Sorting field.
  --to_date
    optional    string    body    End time.
  --used_by
    optional    string    body    Layout type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListLayout/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListLayout/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binding_code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "from_date": "2025-06-30T20:01:25Z+0800",
    "is_built_in": true,
    "is_default": true,
    "is_template": true,
    "layout_type": "DETAIL",
    "limit": 0,
    "name": "name",
    "offset": 10,
    "search_txt": "layout",
    "sort_dir": "ASC",
    "sort_key": "create_time",
    "to_date": "2025-06-30T20:01:25Z+0800",
    "used_by": "DATACLASS"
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
hcloud SecMaster ListLayout/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  data.[N].cloud_pack_id
    string    Subscription ID.
  data.[N].cloud_pack_name
    string    Subscription package name.
  data.[N].cloud_pack_version
    string    Subscription package version.
  data.[N].is_built_in
    boolean    Built-in or not. **true**: Built-in; **false**: Custom.
  data.[N].is_template
    boolean    Layout template.
  data.[N].create_time
    string    Creation time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].parent_id
    string    Parent layout ID.
  data.[N].creator_name
    string    Creator name.
  data.[N].description
    string    Description.
  data.[N].en_description
    string    Description.
  data.[N].id
    string    Subscription ID.
  data.[N].name
    string    Name.
  data.[N].en_name
    string    Name in English.
  data.[N].layout_json
    string    Wizard ID list in the layout.
  data.[N].project_id
    string    Tenant ID.
  data.[N].update_time
    string    Update time.
  data.[N].workspace_id
    string    Workspace ID.
  data.[N].region_id
    string    Region ID.
  data.[N].domain_id
    string    User ID.
  data.[N].thumbnail
    string    Template thumbnail. This parameter cannot be empty when the layout is a template.
  data.[N].used_by
    string    Services that use the template (**DATACLASS**, **AOP_WORKFLOW**, **SECURITY_REPORT**, **DASHBOARD**) and the corresponding fields.
  data.[N].layout_cfg
    string    The parameter specifies which icon is used.
  data.[N].layout_type
    string    Layout type. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].binding_id
    string    Data class ID or workflow ID. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].binding_name
    string    Data class name or workflow name. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].binding_code
    string    Data class name or workflow name. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].fields_sum
    integer    Total number of fields. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].wizards_sum
    integer    Total number of pages. This parameter is not returned when **used_by** is **SECURITY_REPORT** or **DASHBOARD**.
  data.[N].sections_sum
    integer    Total number of system modules.
  data.[N].modules_sum
    integer    Total number of system modules.
  data.[N].tabs_sum
    integer    Total number of custom indicators.
  data.[N].version
    string    SecMaster edition.
  data.[N].boa_version
    string    BOA base version.
  message
    string    Response information.
  offset
    integer    Pagination.
  request_id
    string    Request ID.
  limit
    integer    Number of records on each page.
  success
    boolean    Whether the response is successful.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "binding_code": "Indicator",
      "binding_id": "8e6e880c-caba-3511-88f6-545cc9f2a5bd",
      "binding_name": "Indicator",
      "boa_version": "v3",
      "create_time": "2025-06-30T20:01:25Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "description": "description",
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
    }
  ],
  "limit": 2,
  "message": "Error message",
  "offset": 1,
  "success": true,
  "total": 41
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
