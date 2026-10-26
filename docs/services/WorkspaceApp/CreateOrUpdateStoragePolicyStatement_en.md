# CreateOrUpdateStoragePolicyStatement

Adds or updates a custom policy for storage directory access permissions (if a custom policy exists, the existing policy will be updated).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/storages-policy/actions/create-statements`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateOrUpdateStoragePolicyStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
