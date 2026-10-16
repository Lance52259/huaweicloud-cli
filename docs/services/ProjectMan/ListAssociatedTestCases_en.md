# ListAssociatedTestCases

Querying Associated Wikis

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}/associate-test-cases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Work Item ID
  --limit
    optional    integer    query    Number of records on each page
  --offset
    optional    integer    query    Offset
```

## Examples

```bash
hcloud ProjectMan ListAssociatedTestCases --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  test_cases.[N].case_id
    string    Case ID
  test_cases.[N].case_num
    string    Case No.
  test_cases.[N].case_name
    string    Case Name
  test_cases.[N].case_level
    string    Case Level
  test_cases.[N].status.id
    string    Identifies a status.
  test_cases.[N].status.name
    string    Value of the status ID.
  test_cases.[N].creator.user_num_id
    integer    User ID
  test_cases.[N].creator.user_id
    string    Indicates the user UUID.
  test_cases.[N].creator.user_name
    string    Account name
  test_cases.[N].creator.nick_name
    string    Nickname of the user.
  test_cases.[N].owner.user_num_id
    integer    User ID
  test_cases.[N].owner.user_id
    string    Indicates the user UUID.
  test_cases.[N].owner.user_name
    string    Account name
  test_cases.[N].owner.nick_name
    string    Nickname of the user.
  test_cases.[N].project.project_name
    string    Project name
  test_cases.[N].project.project_id
    string    Project ID
  test_cases.[N].is_base_line
    integer    Baseline or Not
  test_cases.[N].type
    string    Case Type
  test_cases.[N].created_time
    integer    Created
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "test_cases": [
    {
      "case_id": "36cfaab019dc49cdb53b07aefe553f5a",
      "case_level": "2",
      "case_name": "Sample Interface Cases",
      "case_num": "1",
      "created_time": 1233445566000,
      "creator": "string",
      "is_base_line": 0,
      "owner": "string",
      "project": {
        "project_id": "58d9050550c847c89885c1797a718b0c",
        "project_name": "Creating a Project 12"
      },
      "status": "string",
      "type": "1"
    }
  ],
  "total": 0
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
