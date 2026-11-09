# ShowBranch

This API is used to obtain branch details.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/branch`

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
  --branch_name
    required    string    query    **Definition**
    Branch name.
    **Constraints**
    N/A
    **Range**
    1–2,000 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowBranch/v4 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Branch name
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
    boolean    User ID
  protected
    boolean    Protected branch or not
  developers_can_push
    boolean    Whether can be pushed by developers
  developers_can_merge
    boolean    Whether can be merged by developers
  can_push
    boolean    Pushable or not
  default
    boolean    Default branch or not
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_push": true,
  "commit": {
    "author_avatar_url": "",
    "author_email": "****",
    "author_name": "****",
    "authored_date": "2025-02-22T03:11:03Z",
    "committed_date": "2025-02-22T03:11:03Z",
    "committer_avatar_url": "",
    "committer_email": "****",
    "committer_name": "****",
    "created_at": "2025-02-22T03:11:03Z",
    "id": "3e133ffd60e795ce52e092db03ebcc8da43ab471",
    "message": "Create a file****",
    "parent_ids": [
      "****"
    ],
    "short_id": "****",
    "title": "Create file 123123."
  },
  "default": false,
  "developers_can_merge": true,
  "developers_can_push": true,
  "merged": false,
  "name": "12312312",
  "protected": true
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
