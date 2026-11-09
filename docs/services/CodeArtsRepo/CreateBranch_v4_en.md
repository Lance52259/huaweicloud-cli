# CreateBranch

This API is used to create a branch.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/repository/branches`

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
  --branch
    required    string    body    **Definition**
    Branch name.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  --ref
    required    string    body    **Definition**
    Name of the branch to be based on.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  --description
    optional    string    body    **Definition**
    Branch description.
    **Constraints**
    None.
    **Range**
    1–2,000 characters.
    **Default Value**
    N/A.
  --related_ids.[N]
    optional    array<string>    body    Associated work item No.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateBranch/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateBranch/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch": "string",
    "description": "string",
    "ref": "string",
    "related_ids": [
      {}
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  name
    string    Branch name
  default
    boolean    Default branch or not
  can_delete
    boolean    Whether user's branch is the default branch
  can_read
    boolean    Default branch or not
  can_download
    boolean    Default branch or not
  can_push
    boolean    Default branch or not
  commit.id
    string    id
  commit.message
    string    Message
  commit.parent_ids.[N]
    array<string>    Parent node commit ID
  commit.authored_date
    string    Time when the branch was created.
  commit.author_name
    string    Creator name
  commit.author_email
    string    Creator's email.
  commit.committed_date
    string    Code commit date and time
  commit.committer_name
    string    Committer name
  commit.committer_email
    string    Committer email
  commit.open_gpg_verified
    boolean    Whether to enable the GPG verification
  commit.verification_status
    integer    Verification status
  commit.gpg_primary_key_id
    string    Identifier of the GPG public key
  commit.name
    string    Username
  commit.gpg_nick_name
    string    Alias
  commit.gpg_tenant_name
    string    Tenant name
  commit.gpg_user_name
    string    Information about a specific GPG user
  commit.short_id
    string    Short ID
  commit.created_at
    string    Creation time
  commit.title
    string    Title
  commit.author_avatar_url
    string    author_avatar_url
  commit.committer_avatar_url
    string    committer_avatar_url
  commit.relate_url.[N].related_id
    string    Associated work item ID
  commit.relate_url.[N].related_url
    string    Associated work item URL
  commit.nick_name
    string    Title
  commit.tenant_name
    string    tenant_name
  commit.user_name
    string    Username
  commit.author_id
    integer    Author ID.
  merged
    boolean    Whether all commits are merged into the default branch
  protected
    boolean    Protected branch or not
  created_at
    string    Creation time
  creator.id
    integer    **Definition**
    User ID.
  creator.name
    string    **Definition**
    Username.
  creator.username
    string    **Definition**
    Username.
  creator.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  creator.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  creator.avatar_url
    string    User profile picture URL
  creator.avatar_path
    string    User profile picture path
  creator.email
    string    User email
  creator.name_cn
    string    Username (CN)
  creator.web_url
    string    User homepage
  creator.nick_name
    string    User alias
  creator.tenant_name
    string    Tenant name
  creator.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  description
    string    Branch description
  create_source
    string    Branch-based
  create_source_exists
    boolean    Whether the branch to be based exists
  latest_pipeline.id
    integer    Pipeline ID
  latest_pipeline.web_url
    string    Pipeline link
  latest_pipeline.sha
    string    commit id
  latest_pipeline.ref
    string    Branch
  latest_pipeline.status
    string    Pipeline status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  opened_mr_count
    integer    Number of MRs that are being enabled of the branch
  diverging_commit_counts.behind
    integer    Number of commits that lag behind the default branch.
  diverging_commit_counts.ahead
    integer    Number of commits ahead of the default branch.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "can_delete": null,
  "can_download": null,
  "can_push": null,
  "can_read": null,
  "commit": {
    "author_avatar_url": null,
    "author_email": "****",
    "author_name": "****",
    "authored_date": "2025-06-27T01:52:33Z",
    "committed_date": "2025-06-27T01:52:33Z",
    "committer_avatar_url": null,
    "committer_email": "****",
    "committer_name": "****",
    "created_at": "2025-06-27T01:52:33Z",
    "gpg_nick_name": null,
    "gpg_primary_key_id": null,
    "gpg_tenant_name": null,
    "gpg_user_name": null,
    "id": "****",
    "message": "****",
    "name": null,
    "nick_name": null,
    "open_gpg_verified": null,
    "parent_ids": [
      "6ac4a7f56d28c9b76d3a7210608f496c519058be"
    ],
    "relate_url": null,
    "short_id": "****",
    "tenant_name": null,
    "title": "Update ere",
    "user_name": null,
    "verification_status": null
  },
  "create_source": "master",
  "create_source_exists": true,
  "created_at": "2025-07-18T11:24:46+08:00",
  "creator": {
    "avatar_path": null,
    "avatar_url": "",
    "email": "****",
    "error_message": null,
    "id": "****",
    "name": "****",
    "name_cn": "****",
    "nick_name": "****",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "****",
    "username": "****",
    "web_url": "https://example.com/****"
  },
  "default": false,
  "description": "****",
  "diverging_commit_counts": {
    "ahead": 0,
    "behind": 0
  },
  "latest_pipeline": null,
  "merged": false,
  "name": "b6",
  "opened_mr_count": 0,
  "protected": false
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
