# AddRepositoryMembers

This API is used to add repository members in batches.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/members`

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
  --users.[N].repository_role_Id
    optional    string    body    **Definition**
    Role ID.
    **Constraints**
    - N/A.
  --users.[N].tenant_id
    optional    string    body    **Definition**
    Tenant ID.
    **Constraints**
    - N/A.
  --users.[N].tenant_name
    optional    string    body    **Definition**
    Tenant name.
    **Constraints**
    - N/A.
  --users.[N].user_iam_id
    optional    string    body    **Definition**
    IAM user ID
    **Constraints**
    N/A.
  --users.[N].user_name
    optional    string    body    **Definition**
    Username.
    **Constraints**
    N/A.
```

## Examples

1. Run `hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "users": [
      {
        "repository_role_Id": "value",
        "tenant_id": "value",
        "tenant_name": "value",
        "user_iam_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "message": "Members added.",
      "status": "success",
      "tenant_name": "tenant_example",
      "user_iam_id": "9ce763c569e54df38804944fe597ba72",
      "user_name": "test_name",
      "user_nick_name": "nicekName"
    }
  ],
  "status": "success"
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
