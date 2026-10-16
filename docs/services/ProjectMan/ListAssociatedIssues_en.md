# ListAssociatedIssues

Queries the work items associated with the current work item.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}/associated-issues`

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
hcloud ProjectMan ListAssociatedIssues --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  issues.[N].subject
    string    Indicates the title of the work item.
  issues.[N].issue_id
    integer    Work Item ID
  issues.[N].project.project_name
    string    Project name
  issues.[N].project.project_id
    string    Project ID
  issues.[N].user.user_num_id
    integer    User ID
  issues.[N].user.user_id
    string    Indicates the user UUID.
  issues.[N].user.user_name
    string    Account name
  issues.[N].user.nick_name
    string    Nickname of the user.
  issues.[N].status.id
    string    Identifies a status.
  issues.[N].status.name
    string    Value of the status ID.
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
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
