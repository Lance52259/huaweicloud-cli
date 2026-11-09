# BatchCreateDesignTableModelsFromLogic

This API is used to convert a logical model to a physical model and displays information of the physical model.
Exception: If attributes of the target model such as **id** are **null**, call the following API for obtaining the operation result to obtain the error message: GET https://{endpoint}/v1/{project_id}/design/operation-results?operation_type=TRANSFORM_LOGIC_MODEL&operation_id={model_id}, where {model_id} is the path parameter of this API.
Constraints and limitations:
  1. If **target_model_id** does not match **target_model_name**, the former takes precedence over the latter.
  2. If **target_model_id** does not match **dw_type**, no model can be found and a message is displayed.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/design/workspaces/{{model_id}}/transform`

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
  --model_id
    required    string    path    ID of the relational model, which is a string. The value of **model_id** can be obtained from the API used to [obtain a model](ListWorkspaces.xml).
  --dw_type
    required    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --target_model_name
    required    string    body    Name of the workspace.
  --connection_id
    optional    string    body    ID of the data connection to which the converted physical table belongs.
  --database
    optional    string    body    Database to which the converted physical table belongs.
  --description
    optional    string    body    Description.
  --ids.[N]
    optional    array<string>    body    List of the IDs of the logical entities to be materialized
  --queue
    optional    string    body    Queue to which the converted physical table belongs (only for DLI).
  --schema
    optional    string    body    Schema to which the physical table belongs after conversion (only for DWS and PostgreSQL).
  --target_model_id
    optional    string    body    ID of the target relational model, which is a string
    Note: If an existing **target_model_name** is used, this parameter is mandatory and its value must be the same as the existing model ID.
  --update_exist_tables
    optional    boolean    body    Indicates whether to update an existing table.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connection_id": "string",
    "database": "string",
    "description": "string",
    "dw_type": "MRS_HIVE",
    "ids": [
      {}
    ],
    "queue": "string",
    "schema": "string",
    "target_model_id": "string",
    "target_model_name": "string",
    "update_exist_tables": true
  },
  "path": {
    "model_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    ID, which is a string
  data.value.name
    string    Name of the workspace.
  data.value.description
    string    Description.
  data.value.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.frequent
    boolean    Indicates whether it is commonly used.
  data.value.top
    boolean    Hierarchical governance.
  data.value.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.create_by
    string    Creator.
  data.value.update_by
    string    Person who updates the information.
  data.value.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.databases.[N]
    array<string>    Array of database names.
  data.value.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "biz_catalog_ids": null,
      "create_by": "ei_dgc",
      "create_time": "2022-03-16T15:06:59.333+08:00",
      "databases": null,
      "description": "this is an example.",
      "dw_type": "UNSPECIFIED",
      "frequent": false,
      "id": "953670725619867648",
      "is_physical": false,
      "level": null,
      "name": "test",
      "top": true,
      "type": "THIRD_NF",
      "update_by": "ei_dgc",
      "update_time": "2022-03-16T15:06:59.333+08:00"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
