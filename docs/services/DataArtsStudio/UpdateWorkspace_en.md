# UpdateWorkspace

Update the model workspace.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/workspaces`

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
  --name
    required    string    body    Name of the workspace.
  --type
    required    string    body    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  --biz_catalog_ids
    optional    string    body    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  --create_by
    optional    string    body    Creator.
  --create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --databases.[N]
    optional    array<string>    body    Array of database names.
  --description
    optional    string    body    Description.
  --dw_type
    optional    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --frequent
    optional    boolean    body    Indicates whether it is commonly used.
  --id
    optional    string    body    ID, which is a string
  --is_physical
    optional    boolean    body    Indicates whether a table is a physical table.
  --level
    optional    string    body    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  --table_model_prefix
    optional    string    body    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  --top
    optional    boolean    body    Hierarchical governance.
  --update_by
    optional    string    body    Person who updates the information.
  --update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateWorkspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "biz_catalog_ids": "string",
    "create_by": "string",
    "create_time": "string",
    "databases": [
      {}
    ],
    "description": "string",
    "dw_type": "MRS_HIVE",
    "frequent": true,
    "id": "string",
    "is_physical": true,
    "level": "SDI",
    "name": "string",
    "table_model_prefix": "string",
    "top": true,
    "type": "THIRD_NF",
    "update_by": "string",
    "update_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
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
