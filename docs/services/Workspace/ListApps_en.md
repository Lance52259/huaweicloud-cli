# ListApps

Queries applications by name in pagination mode.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Application name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

```bash
hcloud Workspace ListApps --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].id
    string    Unique ID.
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].name
    string    Application name.
  items.[N].version
    string    Version number.
  items.[N].description
    string    Description.
  items.[N].authorization_type
    string    **ALL_USER**: all users
    **ASSIGN_USER**: authorized users
  items.[N].app_file_store.store_type
    string    Storage method:
    **OBS**: OBS bucket storage
    **LINK**: external storage. An accessible download URL is used.
  items.[N].app_file_store.bucket_store.bucket_name
    string    The bucket name is in the format of wks-appcenter-{*project_id*}.
    You need to call the bucket authorization API to authorize access to the bucket.
  items.[N].app_file_store.bucket_store.bucket_file_path
    string    OBS object path.
    Note: *bucket_file_path* is the complete path of the object in OBS and cannot start with a slash (/).
    For example, the bucket has the following directory structure:
      Bucket:
        ├─dir1
        | ├─object1.txt
        | └─object2.txt
        └─object3.txt
    Path of object 1: **dir1/object1.txt**
    Path of object 2: **dir1/object2.txt**
    Path of object 3: **object3.txt**
  items.[N].app_file_store.file_link
    string    Complete file download path.
  items.[N].app_icon_url
    string    Application icon path.
  items.[N].install_type
    string    Installation method:
    **QUIET_INSTALL**: silent installation
        Installation command (silent installation command), for example, ${FILE_PATH} /S.
    **UNZIP_INSTALL**: installation after decompression
        Example: unzip ${FILE_PATH}
    **GUI_INSTALL**: GUI-based installation
    If **install_type** is set to **QUIET_INSTALL** or **UNZIP_INSTALL**, **install_command** cannot be empty.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  items.[N].install_command
    string    Installation command (silent installation command).
    Example: ${FILE_PATH} /S.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  items.[N].uninstall_command
    string    Uninstallation command (silent uninstallation command).
    Example: msiexec /uninstall ${FILE_PATH} /quiet.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  items.[N].support_os
    string    OS type:
    - **Linux**
    - **Windows**
    - **Other**
  items.[N].status
    string    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: forbidden to use
  items.[N].application_source
    string    Application source:
    **CUSTOM**: uploaded by users
    **SYSTEM**: built-in application
    **MARKET**: market application
  items.[N].create_time
    string    Application creation time.
  items.[N].catalog_id
    string    Category ID.
  items.[N].catalog
    string    Category name.
  items.[N].install_info
    string    Installation information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "app_file_store": {
        "bucket_store": {
          "bucket_file_path": "app-file/xxxx.exe",
          "bucket_name": "wks-appcenter-xxxx"
        },
        "file_link": "https://host-addresss/xxxxx.jpg",
        "store_type": "OBS"
      },
      "app_icon_url": "https://host-addresss/xxxxx",
      "application_source": "CUSTOM",
      "authorization_type": "ALL_USER",
      "catalog": "Other",
      "catalog_id": 1,
      "create_time": "2024-12-25T06:56:33.477Z",
      "description": "Application used for testing.",
      "id": "x-xx-xxx",
      "install_command": "${FILE_PATH} /S",
      "install_info": "Installation information",
      "install_type": "QUIET_INSTALL",
      "name": "xxx.exe",
      "status": "NORMAL",
      "support_os": "Windows",
      "tenant_id": "xxx-xx-x-xx",
      "uninstall_command": "msiexec /uninstall ${FILE_PATH} /quiet",
      "version": "v1.1.1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
