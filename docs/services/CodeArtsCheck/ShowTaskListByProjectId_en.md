# ShowTaskListByProjectId

Query the task list of the project based on DEVCLOUD_PROJECT_UUID.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
```

## Examples

```bash
hcloud CodeArtsCheck ShowTaskListByProjectId --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_id
    string    Specifies the task ID.
  tasks.[N].task_name
    string    Indicates the task name.
  tasks.[N].creator_id
    string    Creator ID.
  tasks.[N].git_url
    string    Code Repository Address
  tasks.[N].git_branch
    string    Code repository branch. If the MR mode is used, the value is the source branch.
  tasks.[N].created_at
    string    Created
  tasks.[N].last_check_time
    string    Last Check Time
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "created_at": "2020-02-20 11:21:11",
      "creator_id": "ecadebb5041***9780f3d905e20",
      "git_branch": "master",
      "git_url": "git@codehub.dev****_02201119.git",
      "last_check_time": "2020-02-20 11:37:46",
      "task_id": "435b58e********d01c94a6",
      "task_name": "CSharp_02201119"
    },
    {
      "created_at": "2020-02-20 11:21:11",
      "creator_id": "ecadebb3664*****",
      "git_branch": "master",
      "git_url": "git@codehub.dev****_02201119.git",
      "last_check_time": "2020-02-20 11:37:46",
      "task_id": "435b58343tg5g36907c1384d01c94a6",
      "task_name": "CSharp_066"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
