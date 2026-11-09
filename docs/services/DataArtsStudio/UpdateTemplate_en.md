# UpdateTemplate

This API is used to update a rule template.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/quality/rule-templates/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --id
    required    string    path    id
  --abnormal_table_template
    optional    string    body    Abnormal table template
  --description
    optional    string    body    Description
  --dimension_id
    optional    integer    body    Dimension ID. 1: Completeness; 2: Uniqueness; 3: Timeliness; 4: Validity; 5: Accuracy; 6: Consistency
  --directory_id
    optional    integer    body    Catalog
  --id
    optional    string    body    template id
  --name
    optional    string    body    template name
  --origin_name
    optional    string    body    Original template name before modification
  --publish
    optional    boolean    body    Whether to publish a new version. true: publish a new version; false: save only
  --result_description
    optional    string    body    Result description
  --sql_info
    optional    string    body    SQL content in the template
  --status
    optional    integer    body    Rule template status. 0: offline; 1: published
  --user_define_version_name
    optional    string    body    User-defined version name
  --version_num
    optional    integer    body    Version number obtained when querying template information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "abnormal_table_template": "select ${Output_Columns} from ${Schema_Table1}",
    "description": "this is a test template",
    "dimension_id": 1,
    "directory_id": 0,
    "id": "925419155023364097",
    "name": "ruleTemplate1",
    "origin_name": "ruleTemplate1",
    "publish": false,
    "result_description": "Reference field name: ${1}, number of consistent rows: ${2}, number of inconsistent rows: ${3}, total number of rows: ${4}",
    "sql_info": "select ${Column1},ifnull(a,0),ifnull(b-a,0),ifnull(b,0),ifnull(a/b, 1) from  (select (select count(1) from ${Schema_Table1} where ${Column1} in (select ${Column2} from ${Schema_Table2})) a,(select count(1) from ${Schema_Table1}) b)",
    "status": 1,
    "user_define_version_name": "V1.0",
    "version_num": 1
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    id
  name
    string    name
  category_id
    integer    Catalog ID
  dimension
    string    Dimension. The value can be **Completeness**, **Uniqueness**, **Timelines**, **Validity**, **Accuracy**, or **Consistency**.
  type
    string    Rule type. The options are as follows: **Field**: field-level rule; **Table**: table-level rule; **Database**: database-level rule; **Cross-field**: cross-field rule; **Customize**: custom rule.
  system_template
    boolean    Whether the template is a system template
  sql_info
    string    SQL information
  abnormal_table_template
    string    Abnormal table template
  result_description
    string    Description
  create_time
    integer    Creation time. The value is a 13-digit timestamp accurate to millisecond.
  creator
    string    Creator. Value **System** indicates that the creator is provided by the system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_table_template": "select ${Output_Columns} from ${Schema_Table1}",
  "category_id": 0,
  "create_time": 1640678720014,
  "creator": "System",
  "dimension": "Completeness",
  "id": 925419155023364097,
  "name": "ruleTemplate1",
  "result_description": "Reference field name: ${1}; number of consistent rows: ${2}; number of inconsistent rows: ${3}; total number of rows: ${4}",
  "sql_info": "select ${Column1},ifnull(a,0),ifnull(b-a,0),ifnull(b,0),ifnull(a/b, 1) from  (select (select count(1) from ${Schema_Table1} where ${Column1} in (select ${Column2} from ${Schema_Table2})) a,(select count(1) from ${Schema_Table1}) b)",
  "system_template": true,
  "type": "Table"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
