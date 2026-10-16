# ListIssueRecordsV4

Obtaining the Work Item History

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issue/{{issue_id}}/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Identifies a work item.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
```

## Examples

```bash
hcloud ProjectMan ListIssueRecordsV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Operation record ID (discarded).
  created_time
    integer    Creation time (discarded).
  records.[N].id
    integer    Operation record ID.
  records.[N].created_time
    integer    Time when an operation record is created.
  records.[N].user.user_num_id
    integer    User ID
  records.[N].user.user_name
    string    LoginName
  records.[N].user.nick_name
    string    Nickname
  records.[N].user.user_id
    string    32-bit UUID of a user.
  records.[N].details.[N].property
    string    Operation Attribute
  records.[N].details.[N].old_value
    string    Last Record
  records.[N].details.[N].new_value
    string    Current Value
  records.[N].details.[N].operation
    string    Operation
  records.[N].details.[N].id
    integer    ID of an operation record.
  records.[N].details.[N].name
    string    Field to Be Operated
  total
    integer    Total number of operation records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "1597116605000",
  "id": 1221,
  "records": [
    {
      "created_time": 1617764919000,
      "details": [
        {
          "id": 3597,
          "name": "Title",
          "new_value": 2,
          "old_value": 1,
          "operation": "Batch editing",
          "property": 1
        }
      ],
      "id": 1234,
      "user": {
        "nick_name": "aaa",
        "user_id": "a360371833bf4c558f796fd707b44daf",
        "user_name": "devcloud_devcloud_test_01",
        "user_num_id": 4091
      }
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
