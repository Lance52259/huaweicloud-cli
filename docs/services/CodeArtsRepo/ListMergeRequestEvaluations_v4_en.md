# ListMergeRequestEvaluations

This API is used to obtain the merge request review list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/evaluations`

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Evaluation ID.
  merge_request_id
    integer    **Definition**
    MR ID.
  level
    integer    **Definition**
    Score.
  created_at
    string    **Definition**
    Creation time.
  updated_at
    string    **Definition**
    Update time.
  content
    string    **Definition**
    Evaluation text.
  user.id
    integer    **Definition**
    User ID.
  user.name
    string    **Definition**
    Username.
  user.username
    string    **Definition**
    Username.
  user.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  user.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  user.avatar_url
    string    User profile picture URL
  user.avatar_path
    string    User profile picture path
  user.email
    string    User email
  user.name_cn
    string    Username (CN)
  user.web_url
    string    User homepage
  user.nick_name
    string    User alias
  user.tenant_name
    string    Tenant name
  user.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  custom_evaluations.[N].id
    integer    **Definition**:
    Custom review ID
  custom_evaluations.[N].evaluation_type_id
    integer    Review type ID
  custom_evaluations.[N].level
    integer    Evaluation level
  custom_evaluations.[N].name
    string    Review name
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "content": 1,
    "created_at": "2025-08-07T14:29:41+08:00",
    "custom_evaluations": [
      {
        "evaluation_type_id": 4299,
        "id": 5331,
        "level": 4,
        "name": "Whether the code logic is clear."
      },
      {
        "evaluation_type_id": 4297,
        "id": 5332,
        "level": 5,
        "name": "Whether the code volume is moderate."
      }
    ],
    "id": 5336,
    "level": 5,
    "merge_request_id": 76882,
    "updated_at": "2025-08-07T14:29:41+08:00",
    "user": {
      "avatar_url": null,
      "email": "4396e7d959da4095b30cac0f0b45e6f6@example.com",
      "id": 9443,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "4396e7d959da4095b30cac0f0b45e6f6",
      "web_url": "https://example.com/4396e7d959da4095b30cac0f0b45e6f6"
    }
  }
]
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
