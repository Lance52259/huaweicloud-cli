# UpdateProtectedBranch

This API is used to update a protected branch.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/protected-branch`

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
  --branch_name
    required    string    query    **Definition:**
    Protected branch name or wildcard expression.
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
    Mandatory.
    **Value range:**
    - **push**: Push.
    - **merge**: Merge.
    **Default value:**
    N/A.
  --[N].addition_switchers.[N].enable
    optional    boolean    body    **Definition**:
    Enabled or not
    **Constraints**:
    N/A
    **Value range**:
    - true: enabled
    - false: disabled
    **Default value**:
    N/A
  --[N].addition_switchers.[N].name
    optional    string    body    **Definition**:
    Switch name
    **Constraints**:
    N/A
    **Value range**:
    - allowed_force_push: force push is allowed (disabled by default).
    **Default value**:
    N/A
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

Run `hcloud CodeArtsRepo UpdateProtectedBranch/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateProtectedBranch/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "addition_switchers": [
      {
        "enable": true,
        "name": "value"
      }
    ],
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
    "branch_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateProtectedBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
          "chinese_name": "Committer",
          "id": 23836589,
          "name": "Committer",
          "related_role_id": "8425999e92974f2980b76b08ad423aa1"
        },
        {
          "chinese_name": "Developer",
          "id": 23836590,
          "name": "Developer",
          "related_role_id": "f2464b129b064a6a988734a73c3f366b"
        },
        {
          "chinese_name": "Project manager",
          "id": 23836594,
          "name": "Project manager",
          "related_role_id": "6115a3ddd9044e288c558d1ae827a732"
        },
        {
          "chinese_name": "Test manager",
          "id": 23836597,
          "name": "Test manager",
          "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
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
          "id": 9493,
          "name": "user",
          "nick_name": "user",
          "state": "active",
          "tenant_name": "tenantName",
          "username": "84280e40b7974b9eaff329f8e43a5080"
        }
      ]
    },
    {
      "action": "merge",
      "enable": true,
      "roles": [
        {
          "chinese_name": "Committer",
          "id": 23836589,
          "name": "Committer",
          "related_role_id": "8425999e92974f2980b76b08ad423aa1"
        },
        {
          "chinese_name": "Developer",
          "id": 23836590,
          "name": "Developer",
          "related_role_id": "f2464b129b064a6a988734a73c3f366b"
        },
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
          "id": 9493,
          "name": "user",
          "nick_name": "user",
          "state": "active",
          "tenant_name": "tenantName",
          "username": "84280e40b7974b9eaff329f8e43a5080"
        }
      ]
    }
  ],
  "id": 2112012344,
  "name": "t*"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
