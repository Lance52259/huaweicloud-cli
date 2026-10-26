# UpdateProtectedTag

This API is used to update a protected tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/protected-tag`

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
  --[N]
    required    object    body    -
  --[N].action
    optional    string    body    **Definition:**
    Event name.
    **Constraints:**
    N/A.
    **Value range:**
    - **create**: Create.
    **Default value:**
    N/A.
  --[N].enable
    optional    boolean    body    **Definition:**
    Whether to enable.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  --[N].related_role_ids.[N]
    optional    array<string>    body    **Definition:**
    Associated role ID list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --[N].user_ids.[N]
    optional    array<integer>    body    **Definition:**
    User ID list.
    **Constraints:**
    N/A.
    **Value range:**
    Integer
    **Default value:**
    N/A.
  --[N].user_team_ids.[N]
    optional    array<integer>    body    **Definition:**
    Member group ID list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateProtectedTag/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateProtectedTag/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
  },
  "path": {
    "repository_id": 1
  },
  "query": {
    "tag_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateProtectedTag/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
