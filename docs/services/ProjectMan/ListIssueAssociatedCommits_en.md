# ListIssueAssociatedCommits

Queries the code submission records or branch creation records associated with the current work item.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}/associated-commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Work Item ID
  --limit
    optional    integer    query    Number of records on each page
  --offset
    optional    integer    query    Offset
  --type
    optional    string    query    Query type. The options are commit (submission record) and branch (branch record).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListIssueAssociatedCommits --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListIssueAssociatedCommits --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "issue_id": 1,
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListIssueAssociatedCommits --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  commits.[N].repository_id
    string    Warehouse ID
  commits.[N].branch_name
    string    Branch Name
  commits.[N].commit_id
    string    commit id
  commits.[N].commit_short_id
    string    commit short id
  commits.[N].commit_msg
    string    Commit information
  commits.[N].commit_url
    string    commit URL
  commits.[N].user.user_num_id
    integer    User ID
  commits.[N].user.user_id
    string    Indicates the user UUID.
  commits.[N].user.user_name
    string    Account name
  commits.[N].user.nick_name
    string    Nickname of the user.
  commits.[N].type
    string    Item type.
  commits.[N].create_date
    string    Created
  commits.[N].update_date
    string    Update time.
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
