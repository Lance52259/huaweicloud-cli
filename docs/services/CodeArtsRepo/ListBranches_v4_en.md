# ListBranches

This API is used to obtain the branch list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/branches`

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
  --branch_type
    optional    string    query    **Definition**
    Branch type. By default, all branches are returned. not_protect: unprotected branches are returned.
    **Constraints**
    N/A.
    **Range**
    N/A.
  --creator
    optional    string    query    **Definition**
    Creator, which can be a user ID or IAM ID.
    **Range**
    1–100,000 characters.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --query_view
    optional    string    query    **Definition**
    Branch type.
    **Constraints**
    - my_branches: personal branch.
    - active: active branch.
    - stale: outdated branch.
    - all_branches: all branches.
  --sort
    optional    string    query    **Definition**
    Sorting method.
    **Constraints**
    - name: branch name in descending order.
    - updated_desc: update time in descending order.
    - updated_asc: update time in ascending order.
  --view
    optional    string    query    **Definition**
    Result set attribute. Different results are returned based on the given parameters.
    **Constraints**
    - all: returns all branch information.
    - basic: returns basic branch information.
    - simple: returns simple branch information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListBranches/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "branch_type": "value",
    "creator": "value",
    "limit": 1,
    "offset": 1,
    "query_view": "value",
    "sort": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Branch name
  [N].default
    boolean    Default branch or not
  [N].can_delete
    boolean    Whether user's branch is the default branch
  [N].can_read
    boolean    Default branch or not
  [N].can_download
    boolean    Default branch or not
  [N].can_push
    boolean    Default branch or not
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "can_delete": null,
    "can_download": null,
    "can_push": null,
    "can_read": null,
    "default": true,
    "name": "master"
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
