# CreateDataclassType

This API is used to add a data type.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_id
    required    string    path    Unique ID of a data class.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --enabled
    required    boolean    body    Enabling status of the type. **true**: enabled; **false**: disabled.
  --sla
    required    integer    body    Response duration.
  --business_code
    optional    string    body    ID of the custom type. ID of the created type or subtype. (This parameter is mandatory for the custom type. This parameter is not required for other types.)
  --category
    optional    string    body    Type name. This parameter is mandatory for the alert type, incident type, threat intelligence type, and vulnerability type. This parameter is not required for the custom type.
  --category_code
    optional    string    body    Type ID. This parameter is mandatory for the alert type, incident type, threat intelligence type, and vulnerability type. This parameter is not required for the custom type.
  --dataclass_business_code
    optional    string    body    Business code of the data class type. This parameter is mandatory for the custom type. (This parameter is not required for other types.)
  --description
    optional    string    body    Type description.
  --level
    optional    integer    body    Type level. This parameter is mandatory for the custom type. The options are as follows: **1**: type; **2**: subtype. (This parameter is not required for other types.)
  --name
    optional    string    body    Name of the custom type. Name of the created type or subtype. (This parameter is mandatory for the custom type. This parameter is not required for other types.)
  --sub_category
    optional    string    body    Subtype name. This parameter is mandatory for the alert type and incident type. This parameter is not required for the threat intelligence type, vulnerability type, or custom type.
  --sub_category_code
    optional    string    body    Subtype ID. This parameter is mandatory for the alert type and incident type. This parameter is not required for the threat intelligence type, vulnerability type, or custom type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateDataclassType/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateDataclassType/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_code": "category_code",
    "category": "string",
    "category_code": "category_code",
    "dataclass_business_code": "string",
    "description": "my own type",
    "enabled": true,
    "level": 1,
    "name": "category",
    "sla": 6400,
    "sub_category": "string",
    "sub_category_code": "string"
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Type ID.
  dataclass_id
    string    Data class ID.
  domain_id
    string    Account ID.
  project_id
    string    Project ID.
  workspace_id
    string    Workspace ID.
  region_id
    string    Region ID.
  layout_id
    string    Layout ID.
  layout_name
    string    Layout name.
  category
    string    Category of the data class type.
  category_code
    string    Category code of the data class type.
  sub_category
    string    Data class type name.
  sub_category_code
    string    Business code of the data class type.
  description
    string    Data class type description.
  enabled
    boolean    Status.
  level
    integer    Incident severity.
  is_built_in
    boolean    Built-in or not. **true**: Built-in; **false**: Custom.
  sla
    integer    Response duration.
  creator_id
    string    Creator ID.
  creator_name
    string    Creator name.
  modifier_id
    string    Modifier ID.
  modifier_name
    string    Modifier name.
  create_time
    string    Creation time.
  update_time
    string    Modification time.
  dataclass_business_code
    string    Business code of the data class.
  sub_count
    integer    Number of types under the category.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "TestAlertCategory",
  "category_code": "Test Alert Category Code",
  "create_time": "2025-12-19T17:31:27Z+0800",
  "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "creator_name": "l00644738",
  "dataclass_business_code": "Alert",
  "dataclass_id": "",
  "description": "",
  "domain_id": "",
  "enabled": true,
  "id": "2312dad0-0fc0-314d-bf18-5a87e99c3b16",
  "is_built_in": false,
  "layout_id": "",
  "layout_name": "",
  "modifier_id": "",
  "modifier_name": "",
  "project_id": "15645222e8744afa985c93dab6341da6",
  "region_id": "",
  "sla": 86400000,
  "sub_category": "TestAlertSubType",
  "sub_category_code": "Test Alert Sub Type Code",
  "workspace_id": "ea956472-44a9-47d6-808b-03b95d06f355"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
