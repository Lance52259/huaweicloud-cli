# ShowAverageEvaluation

This API is used to obtain the average rating of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/average-evaluation`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowAverageEvaluation/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  merge_request_id
    integer    **Definition**
    MR ID.
  average_evaluation_level
    number    **Definition**
    Average score of the evaluation.
  evaluations.[N].id
    integer    **Definition**
    Evaluation ID.
  evaluations.[N].merge_request_id
    integer    **Definition**
    MR ID.
  evaluations.[N].level
    integer    **Definition**
    Score.
  evaluations.[N].created_at
    string    **Definition**
    Creation time.
  evaluations.[N].updated_at
    string    **Definition**
    Update time.
  evaluations.[N].content
    string    **Definition**
    Evaluation text.
  evaluations.[N].user.id
    integer    **Definition**
    User ID.
  evaluations.[N].user.name
    string    **Definition**
    Username.
  evaluations.[N].user.username
    string    **Definition**
    Username.
  evaluations.[N].user.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  evaluations.[N].user.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  evaluations.[N].user.avatar_url
    string    User profile picture URL
  evaluations.[N].user.avatar_path
    string    User profile picture path
  evaluations.[N].user.email
    string    User email
  evaluations.[N].user.name_cn
    string    Username (CN)
  evaluations.[N].user.web_url
    string    User homepage
  evaluations.[N].user.nick_name
    string    User alias
  evaluations.[N].user.tenant_name
    string    Tenant name
  evaluations.[N].user.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  custom_evaluations.[N].evaluation_type_id
    integer    **Definition**
    Custom evaluation dimension ID.
  custom_evaluations.[N].name
    string    **Definition**
    Name of a custom evaluation dimension.
  custom_evaluations.[N].level
    number    **Definition**
    Average scores of custom evaluation dimensions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "average_evaluation_level": 4,
  "custom_evaluations": null,
  "evaluations": [
    {
      "content": 5,
      "created_at": "2025-06-20T19:10:59.028+08:00",
      "id": 119953,
      "level": 5,
      "merge_request_id": 3302539,
      "updated_at": "2025-06-20T19:10:59.028+08:00",
      "user": {
        "avatar_path": null,
        "avatar_url": "https://example.com/w3lab/rest/yellowpage/face/example_name/120",
        "email": "example_name_nobody@example.com",
        "id": 223385,
        "name": "example_name",
        "name_cn": "example_name example_name",
        "nick_name": null,
        "state": "active",
        "tenant_name": null,
        "username": "example_name",
        "web_url": "https://example.com/example_name"
      }
    }
  ],
  "merge_request_id": 3302539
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
