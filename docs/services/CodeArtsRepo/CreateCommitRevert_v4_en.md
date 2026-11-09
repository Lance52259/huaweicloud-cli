# CreateCommitRevert

This API is used to roll back a commit.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/repository/commits/{{sha}}/revert`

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
  --sha
    required    string    path    **Definition**
    ID of the rolled back commit.
    **Range**
    String length: 40 characters.
  --branch
    required    string    body    Revert target branch
  --message
    optional    string    body    Commit message
  --with_new_merge_request
    optional    boolean    body    Whether to revert using the MR creation mode
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch": "string",
    "message": "string",
    "with_new_merge_request": true
  },
  "path": {
    "repository_id": 1,
    "sha": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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
    string    8-character commit ID
  created_at
    string    Creation time
  title
    string    Title
  author_avatar_url
    string    Author profile picture URL
  committer_avatar_url
    string    Committer profile picture URL
  state
    string    Use the MR creation mode to revert the result.
  cherry_pick_branch_name
    string    Temporary name of the cherry-pick branch
  revert_branch_name
    string    Temporary name of the revert branch
  iid
    integer    IID of the change request, which is returned only for the change request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "author_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "author_email": "example@example.com",
  "author_name": "example",
  "authored_date": "2025-01-22T02:56:21Z",
  "cherry_pick_branch_name": null,
  "committed_date": "2025-01-22T02:56:21Z",
  "committer_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "committer_email": "example",
  "committer_name": "example",
  "created_at": "2025-01-22T02:56:21Z",
  "gpg_nick_name": null,
  "gpg_primary_key_id": null,
  "gpg_tenant_name": null,
  "gpg_user_name": null,
  "id": "131ef0cb7f641df3590980fa0fb54acb19a573c2",
  "iid": null,
  "message": "revert",
  "name": null,
  "open_gpg_verified": null,
  "parent_ids": [
    "ce25367f2d97093130bc7822ef48d1bb5bd18d86"
  ],
  "revert_branch_name": "revert-commit-0c1239xsd43243-auto",
  "short_id": "131ef0cb",
  "state": "success",
  "title": "Create file Source/rusoft/BRD_RU/radiosw/cmake/utiles.cmake",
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
