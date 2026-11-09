# ListItemCommits

Commit information associated with a work item

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/items/{{item_id}}/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --item_id
    required    string    path    **Definition**:
    Work item ID
    **Constraints**:
    N/A
     **Value range**:
    1 to 128 characters.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --type
    optional    string    query    **Definition**:
    Commit type associated with a work item
    **Constraints**:
    N/A
     **Value range**:
    - commit: commit
    - branch: branch
    - mergerequest: merge request
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListItemCommits/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListItemCommits/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "item_id": "value",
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
hcloud CodeArtsRepo ListItemCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**:
    Association ID
    **Value range**:
    N/A
  [N].title
    string    **Definition**:
    Merge request title
    **Value range**:
    N/A
  [N].result
    integer    **Definition**:
    Repository status
    **Value range**:
    - 1: association succeeded
    - 2: association failed
    - 3: transfer succeeded
  [N].type
    string    **Definition**:
    Associated commit type
    **Value range**:
    - commit: commit
    - branch: branch
    - mergerequest: merge request
  [N].message
    string    **Definition**:
    Cause of the association failure
    **Value range**:
    N/A
  [N].item_id
    string    **Definition**:
    Work item ID
    **Value range**:
    N/A
  [N].repository_id
    string    **Definition**:
    Repository ID
    **Value range**:
    N/A
  [N].branch_name
    string    **Definition**:
    Branch name
    **Value range**:
    N/A
  [N].user_name
    string    **Definition**:
    Username
    **Value range**:
    N/A
  [N].commit_id
    string    **Definition**:
    Commit ID
    **Value range**:
    N/A
  [N].commit_short_id
    string    **Definition**:
    Short commit ID
    **Value range**:
    N/A
  [N].commit_msg
    string    **Definition**:
    Commit message
    **Value range**:
    N/A
  [N].commit_url
    string    **Definition**:
    Commit access address
    **Value range**:
    N/A
  [N].iam_id
    string    **Definition**:
    iamId.
    **Value range**:
    N/A
  [N].create_at
    string    **Definition**:
    Creation time
    **Value range**:
    N/A
  [N].update_at
    string    **Definition**:
    Update time
    **Value range**:
    N/A
  [N].item_url
    string    **Definition**:
    Work item access address
    **Value range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "branch_name": "dev1",
    "commit_id": "9052a9accb4b2838daefeda790bda8c871ee3551",
    "commit_msg": "Update README.md fix #9261401 dev123",
    "commit_short_id": "9052a9ac",
    "commit_url": "https://example.com/codehub/2111984490/9052a9accb4b2838daefeda790bda8c871ee3551/commitdetail",
    "create_at": "2025-09-17T07:58:59Z",
    "iam_id": "c369c68f1ff84679b5a8ed904d8bff1c",
    "id": 2111625445,
    "item_id": "9261401",
    "item_url": "https://example.com/projectman/scrum/936c6b54d29446958a7e668d04eceaac/task/detail/9261401",
    "message": null,
    "repository_id": "2111984490",
    "result": 3,
    "title": null,
    "type": "commit",
    "update_at": "null,",
    "user_name": "CodeHub_beta_dev"
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEV-23-50723",
  "error_msg": "Insufficient permission to query the ticket."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
