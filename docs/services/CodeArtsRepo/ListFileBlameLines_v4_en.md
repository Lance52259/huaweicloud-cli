# ListFileBlameLines

This API is used to obtain file tracing information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/blame`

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
  --file_path
    required    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --sha
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
```

## Examples

```bash
hcloud CodeArtsRepo ListFileBlameLines/v4 --cli-profile=profileName --repository_id=1 --file_path=value --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].commit.id
    string    id
  [N].commit.message
    string    Message
  [N].commit.parent_ids.[N]
    array<string>    Parent node commit ID
  [N].commit.authored_date
    string    Time when the branch was created.
  [N].commit.author_name
    string    Creator name
  [N].commit.author_email
    string    Creator's email.
  [N].commit.committed_date
    string    Code commit date and time
  [N].commit.committer_name
    string    Committer name
  [N].commit.committer_email
    string    Committer email
  [N].commit.open_gpg_verified
    boolean    Whether to enable the GPG verification
  [N].commit.verification_status
    integer    Verification status
  [N].commit.gpg_primary_key_id
    string    Identifier of the GPG public key
  [N].commit.name
    string    Username
  [N].commit.gpg_nick_name
    string    Alias
  [N].commit.gpg_tenant_name
    string    Tenant name
  [N].commit.gpg_user_name
    string    Information about a specific GPG user
  [N].avatar_url
    string    **Definition**
    Profile picture link.
    **Range**
    N/A
  [N].lines.[N].lineNO
    integer    **Definition**
    Number of lines in the file.
  [N].lines.[N].content
    string    **Definition**
    Code line content.
  [N].nick_name
    string    **Definition**
    Alias
    **Range**
    N/A
  [N].tenant_name
    string    **Definition**
    Tenant name.
    **Range**
    N/A
  [N].user_name
    string    **Definition**
    Username.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "avatar_url": "",
    "commit": {
      "author_email": "aa@example.com",
      "author_name": "adad",
      "authored_date": "2025-06-14T06:53:58Z",
      "committed_date": "2025-06-14T06:53:58Z",
      "committer_email": "aa@example.com",
      "committer_name": "adad",
      "description": "Commit message.",
      "gpg_nick_name": null,
      "gpg_primary_key_id": "87E44B5F42161434",
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "92a2693452eea84d3c07850310a63028a82173d4",
      "message": "Update dad",
      "name": "email.com",
      "open_gpg_verified": true,
      "parent_ids": "[test01,test02]",
      "verification_status": 1
    },
    "lines": [
      {
        "content": "adad",
        "lineNO": 2
      },
      {
        "content": "dad2",
        "lineNO": 3
      }
    ],
    "nick_name": "aaa",
    "tenant_name": "aaaa",
    "user_name": "aaaaa"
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
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
