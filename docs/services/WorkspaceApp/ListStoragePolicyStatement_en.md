# ListStoragePolicyStatement

Queries access permission policies of a storage directory.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/storages-policy/actions/list-statements`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud WorkspaceApp ListStoragePolicyStatement --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].policy_statement_id
    string    The following access policies are supported:
    **DEFAULT_1**: client access storage (upload and download); cloud access storage (read and write)
    - **action**: **PutObject**, **DeleteObject**, and **GetObject**
    - **roam_action**: **PutObject**, **DeleteObject**, and **GetObject**
    **DEFAULT_2**: client access storage (download); cloud access storage (read and write)
    - **action**: **GetObject**
    - **roam_action**: **PutObject**, **DeleteObject**, and **GetObject**
    **DEFAULT_3**: client access storage (upload); cloud access storage (read and write)
    - **action**: **PutObject** and **DeleteObject**
    - **roam_action**: **PutObject**, **DeleteObject**, and **GetObject**
    **DEFAULT_4**: client access storage (only the list can be viewed, and upload and download are not allowed); cloud access storage (read only)
    - **action**:
    - **roam_action**: **GetObject**
  items.[N].actions.[N]
    array<string>    All operation permissions on the client storage.
    **PutObject**: upload, modify, rename, and move
    **GetObject**: download
    **DeleteObject**: delete
  items.[N].roam_actions.[N]
    array<string>    All operation permissions on the cloud storage
    **PutObject**: upload, modify, rename, and move
    **GetObject**: download
    **DeleteObject**: delete
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 4,
  "items": [
    {
      "policy_statement_id": "DEFAULT_4",
      "roam_actions": [
        "GetObject"
      ]
    },
    {
      "actions": [
        "PutObject",
        "DeleteObject"
      ],
      "policy_statement_id": "DEFAULT_3",
      "roam_actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ]
    },
    {
      "actions": [
        "GetObject"
      ],
      "policy_statement_id": "DEFAULT_2",
      "roam_actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ]
    },
    {
      "actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ],
      "policy_statement_id": "DEFAULT_1",
      "roam_actions": [
        "PutObject",
        "DeleteObject",
        "GetObject"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
