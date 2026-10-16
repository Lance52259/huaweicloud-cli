# CreateOrUpdateStoragePolicyStatement

Adds or updates a custom policy for storage directory access permissions (if a custom policy exists, the existing policy will be updated).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/storages-policy/actions/create-statements`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --roam_actions.[N]
    required    array<string>    body    All operation permissions on the cloud storage. This field cannot be empty.
    **PutObject**: upload, modify, rename, and move
    **DeleteObject**: delete
    **GetObject**: download
    Note: **PutObject** and **DeleteObject** must be set at the same time.
  --actions.[N]
    optional    array<string>    body    All operation permissions on the client storage.
    This field can be left empty. If this field is left empty, users configured with this policy can only view the file list but cannot upload or download files after accessing the Workspace client.
    **PutObject**: upload, modify, rename, and move
    **DeleteObject**: delete
    **GetObject**: download
    Note: **PutObject** and **DeleteObject** must be set at the same time.
```

## Examples

1. Run `hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actions": [
      {}
    ],
    "roam_actions": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_statement_id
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
  actions.[N]
    array<string>    All operation permissions on the client storage.
    **PutObject**: upload, modify, rename, and move
    **GetObject**: download
    **DeleteObject**: delete
  roam_actions.[N]
    array<string>    All operation permissions on the cloud storage
    **PutObject**: upload, modify, rename, and move
    **GetObject**: download
    **DeleteObject**: delete
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
