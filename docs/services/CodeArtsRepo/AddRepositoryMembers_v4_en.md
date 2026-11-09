# AddRepositoryMembers

This API is used to add repository members in batches.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/members`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "repository_role_Id": "string",
        "tenant_id": "string",
        "tenant_name": "string",
        "user_iam_id": "string",
        "user_name": "string"
      }
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].status
    string    **Definition**
    Whether batch member addition is successful.
    **Constraints**
    - success: all members are added successfully.
    - error: not all members are added.
  [N].result.[N].user_iam_id
    string    **Definition**
    IAM user ID.
    **Constraints**
    N/A.
  [N].result.[N].user_name
    string    **Definition**
    Username.
    **Constraints**
    N/A.
  [N].result.[N].tenant_name
    string    **Definition**
    Tenant name.
    **Constraints**
    - N/A.
  [N].result.[N].user_nick_name
    string    **Definition**
    User alias.
    **Constraints**
    - N/A.
  [N].result.[N].status
    string    **Definition**
    Role ID.
    **Constraints**
    **Constraints**
    - success: adding succeeded.
    - error: adding failed.
  [N].result.[N].message
    string    **Definition**
    Member adding result.
    **Constraints**
    - N/A.
```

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
