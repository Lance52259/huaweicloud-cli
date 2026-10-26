# ExportUsersTemplate

Creates a user template download task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/template/download`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --active_type
    optional    string    query    Activation type.
    - USER_ACTIVATE: The subscriber is activated.
    - ADMIN_ACTIVATE: activated by the administrator
  --language
    optional    string    query    Language.
    - **zh_CN**: Chinese
    - **en_US**: English
```

## Examples

```bash
hcloud Workspace ExportUsersTemplate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
