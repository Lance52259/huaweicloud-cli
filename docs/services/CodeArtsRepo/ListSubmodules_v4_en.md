# ListSubmodules

This API is used to obtain the submodule list of a specified branch or tag in a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/submodules`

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
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListSubmodules/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListSubmodules/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sha": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListSubmodules/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].repo_id
    integer    **Definition**
    Repository ID.
  [N].branch
    string    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes.
  [N].path
    string    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes
  [N].git_url
    string    **Definition**
    Submodule Git address.
  [N].submodule_branch
    string    **Definition**
    Submodule branch name.
    **Range**
    1 to 200 bytes.
  [N].namespace_uuid
    string    Organization name/Organization name.../Repository name
  [N].submodule_repo_id
    integer    **Definition**
    Submodule repository ID.
  [N].repo_name
    string    **Definition**
    Submodule repository name.
  [N].sub_commitId
    string    **Definition**
    Submodule repository commit.
  [N].deployKey_status
    integer    **Definition**:
    Deploy key synchronization status
    **Value range**:
    - 0: not synchronized
    - 1: synchronized
  [N].status
    integer    **Definition**
    Submodule status.
    **Range**
    - 0: abnormal.
    - 1: normal.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "branch": "base64",
    "deployKey_status": 0,
    "git_url": "git@.**.***example.com:12345/repo1122.git",
    "namespace_uuid": "0379d2da2bae4c38b3d2fbbdb6asd2fs",
    "path": "repo1122",
    "repo_id": 2112016472,
    "repo_name": "repo1122",
    "status": 1,
    "sub_commitId": "7963ac02",
    "submodule_branch": "dsds",
    "submodule_repo_id": 2112000256
  }
]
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
