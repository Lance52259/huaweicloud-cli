# CreateCommit

This API is used to create commit information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/repository/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --actions.[N].action
    required    string    body    **Definition**
    Specifies the operation to be performed.
    **Range**
    - create, means to create a file.
    - create_dir: means to create a directory.
    - update: means to update.
    - move: means to move.
    - delete: means to delete.
    - chmod: means to change permissions.
  --actions.[N].file_path
    required    string    body    **Definition**
    File path.
    **Range**
    N/A.
  --branch
    required    string    body    **Definition**
    Branch name.
    **Range**
    N/A.
  --commit_message
    required    string    body    **Definition**
    Commit message.
    **Range**
    N/A.
  --actions.[N].content
    optional    string    body    **Definition**
    File content.
    **Range**
    N/A.
  --actions.[N].encoding
    optional    string    body    **Definition**
    Encoding format.
    **Range**
    - text.
    - base64.
  --actions.[N].execute_filemode
    optional    boolean    body    **Definition**
    Execution file mode.
    **Range**
    - true: enable the execute flag on the file.
    - false: disable the execute flag on the file.
  --actions.[N].last_commit_id
    optional    boolean    body    **Definition**
    Last known file commit ID.
    **Range**
    N/A.
  --actions.[N].previous_path
    optional    string    body    **Definition**
    Previous path.
    **Range**
    N/A.
  --author_email
    optional    string    body    **Definition**
    Author's email address.
    **Range**
    N/A.
  --author_name
    optional    string    body    **Definition**
    Author name.
    **Range**
    N/A.
  --force
    optional    boolean    body    **Definition**
    Forcible commit or not.
    **Range**
    - true: forcible commit.
    - false: not a forcible commit
  --start_branch
    optional    string    body    **Definition**
    Starts a new commit from this branch.
    **Range**
    N/A.
  --stats
    optional    boolean    body    **Definition**
    Whether to include commit statistics.
    **Range**
    - true: includes commit statistics.
    - false: not include commit statistics.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateCommit/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateCommit/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {
        "action": "create",
        "content": "string",
        "encoding": "string",
        "execute_filemode": true,
        "file_path": "string",
        "last_commit_id": true,
        "previous_path": "string"
      }
    ],
    "author_email": "string",
    "author_name": "string",
    "branch": "string",
    "commit_message": "string",
    "force": true,
    "start_branch": "string",
    "stats": true
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateCommit/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    id
  message
    string    Message
  parent_ids.[N]
    array<string>    Parent node commit ID
  authored_date
    string    Time when the branch was created.
  author_name
    string    Creator name
  author_email
    string    Creator's email.
  committed_date
    string    Code commit date and time
  committer_name
    string    Committer name
  committer_email
    string    Committer email
  open_gpg_verified
    boolean    Whether to enable the GPG verification
  verification_status
    integer    Verification status
  gpg_primary_key_id
    string    Identifier of the GPG public key
  name
    string    Username
  gpg_nick_name
    string    Alias
  gpg_tenant_name
    string    Tenant name
  gpg_user_name
    string    Information about a specific GPG user
  short_id
    string    Short ID
  created_at
    string    Creation time
  title
    string    Title
  author_avatar_url
    string    author_avatar_url
  committer_avatar_url
    string    committer_avatar_url
  relate_url.[N].related_id
    string    Associated work item ID
  relate_url.[N].related_url
    string    Associated work item URL
  nick_name
    string    Title
  tenant_name
    string    tenant_name
  user_name
    string    Username
  author_id
    integer    Author ID.
  stats.additions
    integer    **Definition**
    Number of added lines.
    **Range**
    N/A.
  stats.deletions
    integer    **Definition**
    Number of deleted lines.
    **Range**
    N/A.
  stats.total
    integer    **Definition**
    Number of changed lines.
    **Range**
    N/A.
  status
    string    Pipeline status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  last_pipeline.id
    integer    Pipeline ID
  last_pipeline.web_url
    string    Pipeline link
  last_pipeline.sha
    string    commit id
  last_pipeline.ref
    string    Branch
  last_pipeline.status
    string    Pipeline status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  project_id
    integer    **Definition**
    Repository ID.
    **Range**
    N/A.
  merge_request.id
    integer    **Definition**
    MR ID.
    **Range**
    N/A.
  merge_request.iid
    integer    **Definition**
    MR IID.
    **Range**
    N/A.
  merge_request.title
    string    **Definition**
    Title.
    **Range**
    N/A.
  merge_request.description
    string    **Definition**
    Description.
    **Range**
    N/A.
  merge_request.source_branch
    string    **Definition**
    Source branch.
    **Range**
    N/A.
  merge_request.target_branch
    string    **Definition**
    Target branch.
    **Range**
    N/A.
  merge_request.state
    string    **Definition**
    Status.
    **Range**
    N/A.
  merge_request.created_at
    string    **Definition**
    Creation time.
    **Range**
    N/A.
  merge_request.review_mode
    string    **Definition**
    Approval mode.
    **Range**
    N/A.
  merge_request.author.id
    integer    **Definition**
    User ID.
  merge_request.author.name
    string    **Definition**
    Username.
  merge_request.author.username
    string    **Definition**
    Username.
  merge_request.author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  merge_request.author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  merge_request.author.avatar_url
    string    User profile picture URL
  merge_request.author.avatar_path
    string    User profile picture path
  merge_request.author.email
    string    User email
  merge_request.author.name_cn
    string    Username (CN)
  merge_request.author.web_url
    string    User homepage
  merge_request.author.nick_name
    string    User alias
  merge_request.author.tenant_name
    string    Tenant name
  merge_request.author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  merge_request.merge_request_type
    string    **Definition**
    MR type.
    **Range**
    N/A.
  merge_request.moderation_result
    boolean    **Definition**
    Approving result.
    **Range**
    - true: successful.
    - false: failed
  merge_request.moderation_time
    integer    **Definition**
    Timestamp of approving submission.
    **Range**
    N/A.
  merge_request.moderation_status
    integer    **Definition**
    Approving status code.
    **Range**
    N/A.
  merge_request.is_use_temp_branch
    boolean    **Definition**
    Use temporary branch or not.
    **Range**
    - true: yes.
    - false: no.
  code_changes.[N].added_line
    integer    **Definition**
    Number of added lines.
    **Range**
    N/A.
  code_changes.[N].deleted_line
    integer    **Definition**
    Number of deleted lines.
    **Range**
    N/A.
  code_changes.[N].path
    string    **Definition**
    Path.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "author_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "author_email": "example@example.com",
  "author_name": "example",
  "authored_date": "2025-01-22T02:56:21Z",
  "code_changes": null,
  "committed_date": "2025-01-22T02:56:21Z",
  "committer_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "committer_email": "example@example.com",
  "committer_name": "example",
  "created_at": "2025-01-22T02:56:21Z",
  "gpg_nick_name": null,
  "gpg_primary_key_id": null,
  "gpg_tenant_name": null,
  "gpg_user_name": null,
  "id": "d9586a73454ecceb12a53800c293174d601bd4e1",
  "last_pipeline": null,
  "merge_request": null,
  "message": "1234test",
  "name": null,
  "nick_name": "test",
  "open_gpg_verified": null,
  "parent_ids": [
    "ce25367f2d97093130bc7822ef48d1bb5bd18d86"
  ],
  "project_id": 2112029050,
  "relate_url": null,
  "short_id": "131ef0cb",
  "stats": {
    "additions": 0,
    "deletions": 0,
    "total": 0
  },
  "status": null,
  "tenant_name": "test",
  "title": "1234test",
  "user_name": "test",
  "verification_status": 0
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
