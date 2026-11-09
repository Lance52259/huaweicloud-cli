# ListMergeRequestCommits

This API is used to obtain the merge request commit list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --view
    optional    string    query    **Definition**
    Whether to display commits in the simple mode. If simple is passed, commits are displayed in the simple mode. Otherwise, commits are normally displayed.
    **Constraints**
    - simple: commits are displayed in the simple mode.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestCommits/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestCommits/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    commit id
  [N].short_id
    string    Commit short ID
  [N].title
    string    Commit title
  [N].message
    string    Commit message
  [N].author_name
    string    Commit author name
  [N].name
    string    Username
  [N].user_name
    string    Username
  [N].tenant_name
    string    Tenant name
  [N].nick_name
    string    Alias
  [N].authored_date
    string    Initial commit date (local commit date)
  [N].committed_date
    string    Commit date (date when the commit is pushed to the repository)
  [N].committer_name
    string    Committer name
  [N].gpg_primary_key_id
    string    pgp key id
  [N].open_gpg_verified
    boolean    Whether GPG public key verification is enabled
  [N].verification_status
    boolean    Whether GPG public key verification is passed
  [N].parent_ids.[N]
    array<string>    Commit parent commit node
  [N].created_at
    string    Commit creation time recorded in the database
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "author_name": "example_name",
  "authored_date": "2024-12-18T16:09:26+08:00",
  "committed_date": "2024-12-18T16:09:26+08:00",
  "committer_name": "2024-12-18T16:09:26+08:00",
  "created_at": "2024-12-18T16:09:26+08:00",
  "gpg_primary_key_id": "87E44B5F42161434",
  "id": "c31a08bc85418c82f96e70fed197781ad62d3891",
  "message": "Update dev",
  "name": "example.com",
  "nick_name": "example_name",
  "open_gpg_verified": true,
  "parent_ids": [
    "ee792e378901e39008c6cbdd5bf01b056ba56e9b"
  ],
  "short_id": "c31a08bc",
  "tenant_name": "example_name",
  "title": "Update dev",
  "user_name": "example_name",
  "verification_status": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CH.00405011",
  "error_msg": "Request error."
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
