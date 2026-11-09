# ShowProtectedTag

This API is used to obtain a protected tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/protected-tag`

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
  --tag_name
    required    string    query    **Definition:**
    Protected tag name or wildcard list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProtectedTag/v4 --cli-profile=profileName --repository_id=1 --tag_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition:**
    Protection tag ID.
    **Value range:**
    1–2147483647
  name
    string    **Definition:**
    Branch name or wildcard.
    **Value range:**
    N/A.
  actions.[N].action
    string    **Definition:**
    Event name.
    **Value range:**
    N/A.
  actions.[N].enable
    boolean    **Definition:**
    Whether to enable.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
  actions.[N].users.[N]
    array<object>    **Definition:**
    Whitelisted user list.
    **Value range:**
    N/A.
  actions.[N].user_teams.[N].id
    integer    **Definition:**
    User group ID.
    **Value range:**
    1–2147483647
  actions.[N].user_teams.[N].name
    string    **Definition:**
    User group name.
    **Value range:**
    N/A.
  actions.[N].roles.[N].id
    integer    **Definition:**
    Role ID.
    **Value range:**
    1–2147483647
  actions.[N].roles.[N].name
    string    **Definition:**
    Role name.
    **Value range:**
    N/A.
  actions.[N].roles.[N].related_role_id
    string    **Definition:**
    Associated role ID.
    **Value range:**
    N/A.
  actions.[N].roles.[N].chinese_name
    string    **Definition:**
    Role name in Chinese.
    **Value range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "action": "create",
      "enable": true,
      "roles": [
        {
          "chinese_name": "Project administrator",
          "id": 23836595,
          "name": "Administrator",
          "related_role_id": "7a96af96176e4f728f571b8af8551dec"
        }
      ],
      "user_teams": [
        {
          "id": 251,
          "name": "team-2"
        }
      ],
      "users": [
        {
          "avatar_url": "",
          "id": 9124,
          "name": "user1",
          "nick_name": "name",
          "state": "active",
          "tenant_name": "t1",
          "username": "c369c68f1ff84679b5a8ed904d8bff1c"
        }
      ]
    }
  ],
  "id": 124612,
  "name": "ttt6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
