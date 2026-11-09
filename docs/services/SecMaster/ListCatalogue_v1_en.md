# ListCatalogue

This API is used to query the list of directories based on specified conditions.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/catalogues/search`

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
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --analysis_version
    optional    string    body    Security analysis version.
  --catalogue_status
    optional    boolean    body    Built-in or not.
  --catalogue_type
    optional    string    body    Built-in or not.
  --layout_name
    optional    string    body    Layout name.
  --parent_catalogue
    optional    string    body    Level-1 directory name.
  --publisher_name
    optional    string    body    Publisher.
  --second_catalogue
    optional    string    body    Level-2 directory name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCatalogue/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCatalogue/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "analysis_version": "v2",
    "catalogue_status": true,
    "catalogue_type": "custom",
    "layout_name": "name",
    "parent_catalogue": "parent_catalogue",
    "publisher_name": "publisher",
    "second_catalogue": "second"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCatalogue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  data.[N].id
    string    Directory ID.
  data.[N].parent_catalogue
    string    Level-1 directory name.
  data.[N].second_catalogue
    string    Level-2 directory name.
  data.[N].catalogue_status
    boolean    Whether the directory is built in the system.
  data.[N].catalogue_address
    string    Directory address.
  data.[N].layout_id
    string    Layout ID.
  data.[N].layout_name
    string    Layout name.
  data.[N].publisher_name
    string    Publisher.
  data.[N].is_card_area
    boolean    Whether to display the card area.
  data.[N].is_display
    boolean    Whether to display the directory.
  data.[N].is_landing_page
    boolean    Whether the page is a landing page.
  data.[N].is_navigation
    boolean    Whether to display the breadcrumb navigation.
  data.[N].parent_alias_en
    string    Level-1 directory alias (English).
  data.[N].parent_alias_zh
    string    Level-1 directory alias (Chinese).
  data.[N].second_alias_en
    string    Level-2 directory alias (English).
  data.[N].second_alias_zh
    string    Level-2 directory alias (Chinese).
  message
    string    Response information.
  request_id
    string    Request ID.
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
      "catalogue_address": "/ssa/workspace/soc/custom",
      "id": "01a09270-33c1-4918-ab74-dc746acb8f8d",
      "is_card_area": true,
      "is_display": true,
      "is_landing_page": false,
      "is_navigation": true,
      "layout_id": "7685334e-6fc3-4be1-a8f9-f0cd4cf080dc",
      "layout_name": "test",
      "parent_alias_en": "parent_alias_en",
      "parent_alias_zh": "alias_zh",
      "parent_catalogue": "parent_catalogue",
      "publisher_name": "SCC_InfrastructureSecurityService",
      "second_alias_en": "alias_en",
      "second_alias_zh": "alias_zh",
      "second_catalogue": "second"
    }
  ],
  "message": "Error message"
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
