# BatchCreateProtectedBranch

This API is used to create protected branches in batches.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/protected-branches`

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
  --names.[N]
    required    array<string>    body    **Definition:**
    Protected branch name or wildcard array.
    **Constraints:**
    Mandatory. Each item must match at least one branch.
    **Value range:**
    Character string.
    **Default value:**
    N/A.
  --actions.[N].action
    optional    string    body    **Definition:**
    Event name.
    **Constraints:**
    Mandatory.
    **Value range:**
    - **push**: Push.
    - **merge**: Merge.
    **Default value:**
    N/A.
  --actions.[N].addition_switchers.[N].enable
    optional    boolean    body    **Definition**:
    Enabled or not
    **Constraints**:
    N/A
    **Value range**:
    - true: enabled
    - false: disabled
    **Default value**:
    N/A
  --actions.[N].addition_switchers.[N].name
    optional    string    body    **Definition**:
    Switch name
    **Constraints**:
    N/A
    **Value range**:
    - allowed_force_push: force push is allowed (disabled by default).
    **Default value**:
    N/A
  --actions.[N].enable
    optional    boolean    body    **Definition:**
    Whether to enable.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  --actions.[N].related_role_ids.[N]
    optional    array<string>    body    **Definition:**
    Associated role ID list.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --actions.[N].user_ids.[N]
    optional    array<integer>    body    **Definition:**
    User ID list.
    **Constraints:**
    N/A.
    **Value range:**
    Integer
    **Default value:**
    N/A.
  --actions.[N].user_team_ids.[N]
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

1. Run `hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actions": [
      {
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
      }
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

```bash
hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenantName",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenantName",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      }
    ],
    "id": 2112012344,
    "name": "t*"
  },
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
            "id": 9124,
            "name": "test_user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenant",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenant",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      }
    ],
    "id": 2112012345,
    "name": "test"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
