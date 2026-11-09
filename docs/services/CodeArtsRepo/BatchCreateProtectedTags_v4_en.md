# BatchCreateProtectedTags

This API is used to create protected tags in batches in a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/protected-tags`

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
  --names.[N]
    required    array<string>    body    **Definition:**
    Protected tag name or wildcard list.
    **Constraints:**
    Mandatory. Each item must match at least one tag.
    **Value range:**
    Character string.
    **Default value:**
    N/A.
  --actions.[N]
    optional    array<object>    body    **Definition:**
    Event setting list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo BatchCreateProtectedTags/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo BatchCreateProtectedTags/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {}
    ],
    "names": [
      {}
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
hcloud CodeArtsRepo BatchCreateProtectedTags/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Protection tag ID.
    **Value range:**
    1–2147483647
  [N].name
    string    **Definition:**
    Branch name or wildcard.
    **Value range:**
    N/A.
  [N].actions.[N].action
    string    **Definition:**
    Event name.
    **Value range:**
    N/A.
  [N].actions.[N].enable
    boolean    **Definition:**
    Whether to enable.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
  [N].actions.[N].users.[N]
    array<object>    **Definition:**
    Whitelisted user list.
    **Value range:**
    N/A.
  [N].actions.[N].user_teams.[N].id
    integer    **Definition:**
    User group ID.
    **Value range:**
    1–2147483647
  [N].actions.[N].user_teams.[N].name
    string    **Definition:**
    User group name.
    **Value range:**
    N/A.
  [N].actions.[N].roles.[N].id
    integer    **Definition:**
    Role ID.
    **Value range:**
    1–2147483647
  [N].actions.[N].roles.[N].name
    string    **Definition:**
    Role name.
    **Value range:**
    N/A.
  [N].actions.[N].roles.[N].related_role_id
    string    **Definition:**
    Associated role ID.
    **Value range:**
    N/A.
  [N].actions.[N].roles.[N].chinese_name
    string    **Definition:**
    Role name in Chinese.
    **Value range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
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
          },
          {
            "chinese_name": "Test manager",
            "id": 23836597,
            "name": "Test manager",
            "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
          },
          {
            "chinese_name": "customer_role_1",
            "id": 23836612,
            "name": "customer_role_1",
            "related_role_id": "31bcd56943f0491fbc2f410d163f70cc"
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
            "id": 9087,
            "name": "test11",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "04ef19ad5eaf4b8c9cf2451d3536202d"
          },
          {
            "avatar_url": "",
            "id": 9090,
            "name": "test3",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "ba1bd837aa09470ba4ccf0cebb837f89"
          },
          {
            "avatar_url": "",
            "id": 9093,
            "name": "test444",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "a225d72a70df46c3a15915285be1eeb3"
          }
        ]
      }
    ],
    "id": 124607,
    "name": "ttt7"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
