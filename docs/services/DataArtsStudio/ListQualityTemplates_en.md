# ListQualityTemplates

This API is used to obtain the list of rule templates.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/rule-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --category_id
    optional    integer    query    category id
  --creator
    optional    string    query    Creator
  --limit
    optional    integer    query    Number of records on each page. The maximum value is **100**.
  --name
    optional    string    query    name
  --offset
    optional    integer    query    Pagination offset
  --system_template
    optional    boolean    query    Whether to query only system templates
```

## Examples

1. Run `hcloud DataArtsStudio ListQualityTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListQualityTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "creator": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "system_template": true
  }
}
```

```bash
hcloud DataArtsStudio ListQualityTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of rule templates
  resources.[N].id
    integer    id
  resources.[N].name
    string    name
  resources.[N].category_id
    integer    Catalog ID
  resources.[N].dimension
    string    Dimension. The value can be **Completeness**, **Uniqueness**, **Timelines**, **Validity**, **Accuracy**, or **Consistency**.
  resources.[N].type
    string    Rule type. The options are as follows: **Field**: field-level rule; **Table**: table-level rule; **Database**: database-level rule; **Cross-field**: cross-field rule; **Customize**: custom rule.
  resources.[N].system_template
    boolean    Whether the template is a system template
  resources.[N].sql_info
    string    SQL information
  resources.[N].abnormal_table_template
    string    Abnormal table template
  resources.[N].result_description
    string    Description
  resources.[N].create_time
    integer    Creation time. The value is a 13-digit timestamp accurate to millisecond.
  resources.[N].creator
    string    Creator. Value **System** indicates that the creator is provided by the system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "resources": [
    {
      "abnormal_table_template": "",
      "category_id": 0,
      "create_time": 1661412950486,
      "creator": "ei",
      "dimension": "Uniqueness",
      "id": 1012384820829081600,
      "name": "test",
      "result_description": "row : ${1}",
      "sql_info": "select count(*) from ${Schema_Table1}",
      "system_template": false,
      "type": "Table"
    },
    {
      "abnormal_table_template": "",
      "category_id": 0,
      "create_time": 1571328000000,
      "creator": "System",
      "dimension": "Accuracy",
      "id": 1,
      "name": "Number of table rows",
      "result_description": "Total number of rows: ${1}",
      "sql_info": "select count(1) from ${Schema_Table1}",
      "system_template": true,
      "type": "Table"
    }
  ]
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
