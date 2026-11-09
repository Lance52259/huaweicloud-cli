# ResetLinkAttributeAndStandard

Associate attributes with data standards.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/standards/attribute`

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
  --biz_type
    required    string    body    Table type. The default value is TABLE_MODEL.
    Options:
    - TABLE_MODEL: relationship model (logical model/physical model)
    - AGGREGATION_LOGIC_TABLE: summary table
    - FACT_LOGIC_TABLE: fact table
    - DIMENSION: dimension
    - DIMENSION_LOGIC_TABLE: dimension table
  --ids.[N]
    required    array<string>    body    Attribute ID list, which is a string
  --stand_row_id
    required    string    body    ID of the associated data standard, which is a string
  --table_id
    required    string    body    Table ID, which is a string
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ResetLinkAttributeAndStandard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ResetLinkAttributeAndStandard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "biz_type": "TABLE_MODEL",
    "ids": [
      {}
    ],
    "stand_row_id": "string",
    "table_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ResetLinkAttributeAndStandard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.ids.[N]
    array<string>    Attribute ID list, which is a string
  data.value.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.table_id
    string    Table ID, which is a string
  data.value.biz_type
    string    Table type. The default value is TABLE_MODEL.
    Options:
    - TABLE_MODEL: relationship model (logical model/physical model)
    - AGGREGATION_LOGIC_TABLE: summary table
    - FACT_LOGIC_TABLE: fact table
    - DIMENSION: dimension
    - DIMENSION_LOGIC_TABLE: dimension table
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "biz_type": "TABLE_MODEL",
      "ids": [
        "873243083737899009"
      ],
      "stand_row_id": "873241295328616449",
      "table_id": "873243083737899008"
    }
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
