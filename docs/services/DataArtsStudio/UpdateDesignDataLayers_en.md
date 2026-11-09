# UpdateDesignDataLayers

This API is used to modify or delete a data warehouse layer.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/design/data-layers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --levels.[N].description
    optional    string    body    description of data layer.
  --levels.[N].disabled_customized_field_ids.[N]
    optional    array<string>    body    The hierarchical list of disabled customizations, including table-level customizations and field-level customizations.
  --levels.[N].id
    optional    string    body    ID of data layer.
  --levels.[N].is_default
    optional    boolean    body    Whether it is a default tier that cannot be deleted, including SDI\DWR\DM.
  --levels.[N].level
    optional    integer    body    level, start from 1.
  --levels.[N].name
    optional    string    body    name.
  --levels.[N].type
    optional    string    body    THE TYPES OF DATA WAREHOUSE HIERARCHIES CAN BE RELATIONAL MODELING (ER), DIMENSIONAL MODELING (DIMENSION), AND DATA MART (DM).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateDesignDataLayers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateDesignDataLayers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "levels": [
      {
        "description": "string",
        "disabled_customized_field_ids": [
          {}
        ],
        "id": "string",
        "is_default": true,
        "level": 0,
        "name": "string",
        "type": "THIRD_NF"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateDesignDataLayers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].id
    string    ID of data layer.
  data.value.[N].level
    integer    level, start from 1.
  data.value.[N].name
    string    name.
  data.value.[N].type
    string    THE TYPES OF DATA WAREHOUSE HIERARCHIES CAN BE RELATIONAL MODELING (ER), DIMENSIONAL MODELING (DIMENSION), AND DATA MART (DM).
  data.value.[N].description
    string    description of data layer.
  data.value.[N].is_default
    boolean    Whether it is a default tier that cannot be deleted, including SDI\DWR\DM.
  data.value.[N].disabled_customized_field_ids.[N]
    array<string>    The hierarchical list of disabled customizations, including table-level customizations and field-level customizations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "description": "string",
        "disabled_customized_field_ids": [
          "string"
        ],
        "id": "string",
        "is_default": true,
        "level": 0,
        "name": "string",
        "type": "THIRD_NF"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
