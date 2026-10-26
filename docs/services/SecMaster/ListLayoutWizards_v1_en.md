# ListLayoutWizards

This API is used to query all layouts.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/{{layout_id}}/wizards`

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
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    Pagination.
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Default Value**
    DESC
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    - **create_time**: creation time
    - **update_time**: update time.
    
    **Constraints**
    N/A
    **Range**
    - create_time
    - update_time
    
    **Default Value**
    create_time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListLayoutWizards/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListLayoutWizards/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "layout_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListLayoutWizards/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
