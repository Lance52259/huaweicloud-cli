# ListTrees

This API is used to view the branch file list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/trees`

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
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --path
    optional    string    query    **Definition**
    File path.
    **Range**
    1–100,000 characters.
  --recursive
    optional    boolean    query    **Definition**
    Whether to use recursive query.
  --ref
    optional    string    query    **Definition**
    Reference, which can be a branch name, label name, or commit ID. If this parameter is not transferred, the default branch is used.
    **Range**
    1–2,000 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListTrees/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTrees/v4 --skeleton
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
    "path": "value",
    "recursive": true,
    "ref": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListTrees/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Unique file identifier.
  [N].name
    string    File name
  [N].type
    string    Object type
  [N].path
    string    File path
  [N].mode
    string    Mode structure
  [N].submodule_link
    string    Submodule link
  [N].submodule_branch
    string    Submodule branch
  [N].md5
    string    MD5 value
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": "*****",
    "md5": "59b514174bffe4ae402b3d63aad79fe0",
    "mode": "040000",
    "name": "images",
    "path": "images",
    "submodule_branch": null,
    "submodule_link": null,
    "type": "tree"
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
