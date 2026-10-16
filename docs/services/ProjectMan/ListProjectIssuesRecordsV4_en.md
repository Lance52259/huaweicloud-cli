# ListProjectIssuesRecordsV4

Querying Historical Records of All Work Items in a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The minimum number of records on each page is 1 and the maximum number is 100.
  --offset
    optional    integer    query    The offset starts from 0 and is an integer multiple of limit. limit=10,offset=0,10,20...
  --operated_time_interval
    optional    string    query    Time when a work item is changed (start time and end time of the query).
```

## Examples

```bash
hcloud ProjectMan ListProjectIssuesRecordsV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].field_key
    string    Field to Be Operated
  records.[N].field_name
    string    Meanings of operation fields
  records.[N].id
    integer    Specifies the historical record ID.
  records.[N].issue_id
    integer    Identifies a work item.
  records.[N].new_value
    string    New value, which is a JSON character string.
  records.[N].old_value
    string    Value before the change, which is a JSON character string.
  records.[N].operated_time
    integer    Time when the change occurs.
  records.[N].operation
    string    Operation type, which can be create, modify, or delete.
  records.[N].operator.user_id
    string    User UUID
  records.[N].operator.user_num_id
    integer    User Digital ID
  records.[N].operator.id
    integer    Specifies the user ID.
  records.[N].operator.name
    string    User Name
  records.[N].operator.nick_name
    string    Nickname
  records.[N].property
    string    Changed Attribute
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "field_key": "status",
      "field_name": "Status",
      "id": 789,
      "issue_id": 123,
      "new_value": "{\"id\":\"2\", \"name\":\"Developing\"}",
      "old_value": "{\"id\":\"1\", \"name\":\"Create\"}",
      "operated_time": 1601175640000,
      "operation": "Modify",
      "operator": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "property": "attr"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
