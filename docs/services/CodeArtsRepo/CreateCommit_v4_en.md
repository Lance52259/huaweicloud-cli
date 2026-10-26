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
        "action": "value",
        "content": "value",
        "encoding": "value",
        "execute_filemode": true,
        "file_path": "value",
        "last_commit_id": true,
        "previous_path": "value"
      }
    ],
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "force": true,
    "start_branch": "value",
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
