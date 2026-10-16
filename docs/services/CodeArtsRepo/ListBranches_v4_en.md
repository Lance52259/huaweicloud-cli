# ListBranches

This API is used to obtain the branch list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/branches`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo ListBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListBranches/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsRepo ListBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
