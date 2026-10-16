# ShowTemplatesDetail

This API is used to obtain the details of a rule template.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/rule-templates/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --id
    required    integer    path    id
```

## Examples

```bash
hcloud DataArtsStudio ShowTemplatesDetail --cli-profile=profileName --project_id=value --workspace=value --id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
