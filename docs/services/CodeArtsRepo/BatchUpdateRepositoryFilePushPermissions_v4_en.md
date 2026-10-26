# BatchUpdateRepositoryFilePushPermissions

This API is used to update the push permission of repository files in batches.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/file-push-permissions`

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
  --permissions.[N].actions.[N]
    optional    object    body    **Definition**
    Event setting list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --permissions.[N].actions.[N].action
    optional    string    body    **Definition**
    Event name.
    **Constraints**
    N/A
    **Range**
      - push: push.
    **Default Value**
    N/A
  --permissions.[N].actions.[N].enable
    optional    boolean    body    **Definition:**
    Whether to enable.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  --permissions.[N].actions.[N].related_role_ids.[N]
    optional    array<string>    body    **Definition:**
    Associated role ID list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --permissions.[N].actions.[N].user_ids.[N]
    optional    array<integer>    body    **Definition:**
    User ID list.
    **Constraints:**
    N/A.
    **Value range:**
    Integer
    **Default value:**
    N/A.
  --permissions.[N].actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **Definition:**
    Member group ID list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --permissions.[N].id
    optional    integer    body    **Definition**
    Repository file push permission ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --permissions.[N].path
    optional    string    body    **Definition**
    Directory path or wildcard.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permissions": [
      {
        "actions": [
          {
            "action": "value",
            "enable": true,
            "related_role_ids": [
              {}
            ],
            "user_ids": [
              {}
            ],
            "user_team_ids": [
              {}
            ]
          }
        ],
        "id": 1,
        "path": "value"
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
hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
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
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
