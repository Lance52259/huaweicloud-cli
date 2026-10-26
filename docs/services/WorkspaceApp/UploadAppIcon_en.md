# UploadAppIcon

Modifies custom application icons.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/{{app_id}}/icon`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --app_id
    required    string    path    Application ID.
  --data
    optional    file    formData    Application icon, in PNG format. Max. 8 KB.
  --icon_url
    optional    string    formData    Base64-encoded PNG icon.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UploadAppIcon --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UploadAppIcon --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "data": "path/to/file",
    "icon_url": "value"
  },
  "path": {
    "app_group_id": "value",
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UploadAppIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID.
  name
    string    Application name.
  version
    string    Application version.
  command_param
    string    Startup command line parameters.
  execute_path
    string    Execution path.
  work_path
    string    Application working directory.
  icon_path
    string    Path of an application icon.
  icon_index
    integer    Index of an application icon.
  description
    string    Application description.
  app_group_id
    string    Application group ID.
  state
    string    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: disabled
  tenant_id
    string    Tenant ID.
  publish_at
    string    Publish time.
  source_type
    integer    Application type.
    **1**: built-in application
    **2**: image application
    **3**: user-defined application.
  publisher
    string    Application publisher.
  icon_url
    string    Icon URL.
  publishable
    boolean    Whether the application can be published:
    - **true**: publishable
    - **false**: unpublishable
  sandbox_enable
    boolean    Whether to run in sandbox mode. Options:
    - **false**: no
    - **true**: yes
  is_pre_boot
    boolean    Whether to enable application pre-starting. Options:
    - **false**: disabled
    - **true**: enabled
  pre_launch_policy
    integer    Pre-starting status. **0**: disabled; **1**: session pre-starting; **3**: application pre-starting.
  app_extended_info.extended_info.{*}
    string    Key-value pair mapping of extended information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_group_id": "1",
  "command_param": "",
  "description": "Google Chrome.",
  "execute_path": "C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
  "icon_index": 1,
  "icon_path": "C:\\Users\\zhangSan\\AppData\\Local\\Google\\Chrome.png",
  "icon_url": "https://workspace*****.obs.cn-north-**.myhuaweicloud.com/1.png",
  "id": "1",
  "name": "Chrome",
  "publish_at": "2022-03-07T10:40:43.858Z",
  "publishable": false,
  "publisher": "Google Chrome",
  "sandbox_enable": false,
  "source_type": 2,
  "state": "NORMAL",
  "tenant_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "version": "99.0.4844.51",
  "work_path": "C:\\Users\\zhangSan\\AppData\\Local\\Google\\Chrome"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
