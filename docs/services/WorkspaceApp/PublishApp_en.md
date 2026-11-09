# PublishApp

Publishes application in batch. Any name duplicate is not allowed.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --items.[N].execute_path
    required    string    body    Execution path.
  --items.[N].name
    required    string    body    Application name. Requirements:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Cannot contain characters like :^;|~`{}[]<>.
    3. Contains 1 to 64 characters.
  --items.[N].source_type
    required    integer    body    Application type:
    - **1**: reserved but unavailable
    - **2**: image application
    - **3**: custom application
  --items.[N].app_extended_info.extended_info.{*}
    optional    string    body    Key-value pair mapping of extended information
  --items.[N].command_param
    optional    string    body    Command parameters for starting an application.
  --items.[N].description
    optional    string    body    Application description.
  --items.[N].icon_index
    optional    integer    body    Index of an application icon.
  --items.[N].icon_path
    optional    string    body    Path of an application icon.
  --items.[N].icon_uri
    optional    string    body    Icon address. This field is not used currently.
    > - The default size of an image is 8 KB, that is, 1,024 x 8 bytes.
    > - If the data format is data;image/png;base64,iVBORw0KGgoAAAANS, the actual size is original size x 4/3 + 4 bytes.
  --items.[N].is_pre_boot
    optional    boolean    body    Whether to enable session pre-starting.
  --items.[N].pre_launch_policy
    optional    integer    body    Pre-starting status. **0**: disabled; **1**: session pre-starting; **3**: application pre-starting.
  --items.[N].publisher
    optional    string    body    Application publisher.
  --items.[N].sandbox_enable
    optional    boolean    body    Whether to run in sandbox mode. Options:
    - **false**: no
    - **true**: yes
  --items.[N].source_image_ids.[N]
    optional    array<string>    body    Image IDs. Max. 20.
  --items.[N].version
    optional    string    body    Application version number.
  --items.[N].work_path
    optional    string    body    Application working path.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp PublishApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp PublishApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "items": [
      {
        "app_extended_info": {
          "extended_info": {
            "{*}": "value"
          }
        },
        "command_param": "",
        "description": "Google Chrome",
        "execute_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
        "icon_index": 1,
        "icon_path": "C:\\Program Files\\7-Zip\\7zFM.exe",
        "icon_uri": "https://localhost/workspace/apss/a31adf13df14fsdf1.png",
        "is_pre_boot": true,
        "name": "Chrome",
        "pre_launch_policy": 0,
        "publisher": "Google Chrome",
        "sandbox_enable": false,
        "source_image_ids": [
          {}
        ],
        "source_type": 2,
        "version": "99.0.4844.51",
        "work_path": "C:\\Program Files\\7-Zip"
      }
    ]
  },
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp PublishApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Application ID.
  items.[N].name
    string    Application name.
  items.[N].version
    string    Application version.
  items.[N].command_param
    string    Startup command line parameters.
  items.[N].execute_path
    string    Execution path.
  items.[N].work_path
    string    Application working directory.
  items.[N].icon_path
    string    Path of an application icon.
  items.[N].icon_index
    integer    Index of an application icon.
  items.[N].description
    string    Application description.
  items.[N].app_group_id
    string    Application group ID.
  items.[N].state
    string    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: disabled
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].publish_at
    string    Publish time.
  items.[N].source_type
    integer    Application type.
    **1**: built-in application
    **2**: image application
    **3**: user-defined application.
  items.[N].publisher
    string    Application publisher.
  items.[N].icon_url
    string    Icon URL.
  items.[N].publishable
    boolean    Whether the application can be published:
    - **true**: publishable
    - **false**: unpublishable
  items.[N].sandbox_enable
    boolean    Whether to run in sandbox mode. Options:
    - **false**: no
    - **true**: yes
  items.[N].is_pre_boot
    boolean    Whether to enable application pre-starting. Options:
    - **false**: disabled
    - **true**: enabled
  items.[N].pre_launch_policy
    integer    Pre-starting status. **0**: disabled; **1**: session pre-starting; **3**: application pre-starting.
  items.[N].app_extended_info.extended_info.{*}
    string    Key-value pair mapping of extended information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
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
      "version": "19.0.0.0",
      "work_path": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
