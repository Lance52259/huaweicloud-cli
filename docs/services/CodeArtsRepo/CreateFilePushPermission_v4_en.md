# CreateFilePushPermission

This API is used to create the repository file push permission.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/file-push-permissions`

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
  --path
    required    string    body    **Definition**
    Directory path or wildcard.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --actions.[N]
    optional    array<object>    body    **Definition**
    Event setting list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateFilePushPermission/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateFilePushPermission/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {}
    ],
    "path": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateFilePushPermission/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Repository file push permission ID.
    **Range**
    1-2147483647
  path
    string    **Definition**
    Directory path or wildcard.
    **Range**
    N/A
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
      "action": "push",
      "enable": true,
      "roles": [
        {
          "chinese_name": "Project manager",
          "id": 23836594,
          "name": "Project manager",
          "related_role_id": "6115a3ddd9044e288c558d1ae827a732"
        }
      ],
      "user_teams": [
        {
          "id": 247,
          "name": "team-1"
        }
      ],
      "users": [
        {
          "avatar_url": "",
          "id": 7574,
          "name": "user",
          "nick_name": "user",
          "state": "active",
          "tenant_name": "tenant",
          "username": "a618e34bd5704be3ae3395dfede06041"
        }
      ]
    }
  ],
  "id": 44,
  "path": "33"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
