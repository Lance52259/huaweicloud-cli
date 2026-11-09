# UpdateApp

Modifies application information.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/{{app_id}}`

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
  --app_extended_info.extended_info.{*}
    optional    string    body    Key-value pair mapping of extended information
  --command_param
    optional    string    body    Command parameters for starting an application.
  --description
    optional    string    body    Application description.
  --execute_path
    optional    string    body    Execution path.
  --name
    optional    string    body    Application name. Requirements:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 1 to 64 characters.
  --sandbox_enable
    optional    boolean    body    Indicates whether to enable running in sandbox mode. Options:
    - **false**: no
    - **true**: yes
  --state
    optional    string    body    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: disabled
  --version
    optional    string    body    Application version number.
  --work_path
    optional    string    body    Application working path.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_extended_info": {
      "extended_info": {
        "{*}": "value"
      }
    },
    "command_param": "",
    "description": "Google Chrome",
    "execute_path": "C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
    "name": "Chrome",
    "sandbox_enable": false,
    "state": "NORMAL",
    "version": "99.0.4844.51",
    "work_path": "C:\\Users\\zhangSan\\AppData\\Local\\Google\\Chrome"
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
hcloud WorkspaceApp UpdateApp --cli-profile=profileName --cli-jsonInput=request.json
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
  "app_group_id": "656582710889807872",
  "command_param": "",
  "description": "",
  "execute_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
  "icon_index": 0,
  "icon_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
  "id": "656599335839993860",
  "name": "7-Zip File Manager",
  "publish_at": "2024-01-15T08:39:56.265Z",
  "publisher": "Igor Pavlov",
  "sandbox_enable": false,
  "source_type": 2,
  "state": "NORMAL",
  "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
  "version": "19.0.0.1",
  "work_path": "C:\\Program Files\\7-Zip"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
