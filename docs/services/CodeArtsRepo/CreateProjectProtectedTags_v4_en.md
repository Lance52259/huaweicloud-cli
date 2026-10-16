# CreateProjectProtectedTags

This API is used to create a protected tag under a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/protected-tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Definition**:
    Protected tag name
    **Value range**
    1–1,000 characters.
  --actions.[N].action
    optional    string    body    **Definition**:
    Event name
    ** Value range: read (query); create-delete (create and delete); create (create)**
    1–1,000 characters.
  --actions.[N].enable
    optional    boolean    body    **Definition**:
    Enabled or not
  --actions.[N].related_role_ids.[N]
    optional    array<string>    body    **Definition**:
    Associated role ID list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --actions.[N].user_ids.[N]
    optional    array<integer>    body    **Definition**:
    User ID list
    **Constraints**:
    N/A
    **Value range**:
    Integer
    **Default value**:
    N/A
  --actions.[N].user_names.[N]
    optional    array<string>    body    **Definition**:
    User name list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **Definition**:
    Member group ID list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --actions.[N].user_team_names.[N]
    optional    array<string>    body    **Definition**:
    Member group name list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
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
        "user_names": [
          {}
        ],
        "user_team_ids": [
          {}
        ],
        "user_team_names": [
          {}
        ]
      }
    ],
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "action": "create",
      "enable": true,
      "related_role_ids": [
        "6115a3ddd9044e288c558d1ae827a732",
        "8425999e92974f2980b76b08ad423aa1",
        "f2464b129b064a6a988734a73c3f366b",
        "24f72d0b611746c3a43da596ea5065f5"
      ],
      "user_ids": [
        9124
      ],
      "user_names": [],
      "user_team_ids": [
        247
      ],
      "user_team_names": []
    }
  ],
  "name": "123"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
