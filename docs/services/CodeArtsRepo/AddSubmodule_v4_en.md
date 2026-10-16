# AddSubmodule

This API is used to create a submodule.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/repository/submodules`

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
  --branch_name
    required    string    body    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes
    **Constraints**
    Existing branch under the repository.
  --commit_message
    required    string    body    Commit message.
  --file_path
    required    string    body    File path of the submodule under the repository.
  --subrepo_branch
    required    string    body    **Definition**
    Submodule branch name.
    **Range**
    1 to 200 bytes
    **Constraints**
    Existing branch under the target repository.
  --subrepo_id
    required    string    body    ID of the repository where the submodule locates
```

## Examples

1. Run `hcloud CodeArtsRepo AddSubmodule/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddSubmodule/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "branch_name": "value",
    "commit_message": "value",
    "file_path": "value",
    "subrepo_branch": "value",
    "subrepo_id": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddSubmodule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "e7a2c9c8a3672ee82b8eb5f771f468e1f6d50282",
  "status": "success"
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
