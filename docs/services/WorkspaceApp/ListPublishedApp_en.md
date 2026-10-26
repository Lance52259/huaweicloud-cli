# ListPublishedApp

Queries published applications.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-groups/{{app_group_id}}/apps`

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
    optional    string    query    Application ID.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Application name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --state
    optional    string    query    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: disabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListPublishedApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListPublishedApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListPublishedApp --cli-profile=profileName --cli-jsonInput=request.json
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
      "app_group_id": "575772274859184144",
      "command_param": "yQhK1urkWx0XR8ILGdSeFvqJYyMHURzP",
      "description": "Application description 256261241750805.",
      "execute_path": "C:\\Program Files (x86)\\Google application\\appH7wqKcwpfk\\app0256aVegjU\\chrome.exe",
      "icon_index": 1499,
      "icon_path": "C:\\Users\\zhangSan\\AppData\\Local application\\Google\\appAXwSgdKA1FyDkbejBs2f.jpg",
      "icon_url": "",
      "id": "575772278315290631",
      "is_pre_boot": false,
      "name": "Application name 2531691942",
      "publish_at": "2023-06-06T14:13:58.914Z",
      "publisher": "tPPgWwxy5T130lX",
      "sandbox_enable": false,
      "source_type": 2,
      "state": "NORMAL",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "version": "V1.9202534394",
      "work_path": "C:\\Users\\zhangssan\\AppData application\\Local\\Google\\app5P521tF0RMkLrihaO0DR"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
