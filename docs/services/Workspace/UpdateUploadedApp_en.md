# UpdateUploadedApp

Modifies an application.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PATCH /v1/{{project_id}}/app-center/apps/{{app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --app_file_store.bucket_store.bucket_file_path
    optional    string    body    OBS object path.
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
  --app_file_store.bucket_store.bucket_name
    optional    string    body    The bucket name is in the format of wks-appcenter-{*project_id*}.
    You need to call the bucket authorization API to authorize access to the bucket.
  --app_file_store.file_link
    optional    string    body    Complete file download path.
  --app_file_store.store_type
    optional    string    body    Storage method:
    **OBS**: OBS bucket storage
    **LINK**: external storage. An accessible download URL is used.
  --app_icon_url
    optional    string    body    Image path. An accessible URL or DataURIscheme can be used.
    Accessible URL: https://abc.a.ab.a/abc/ab.jpg
    **DataURIscheme**: **data;image/png;base64,iVBORw0KGgoAAAANS**. When **dataURLStream** is used, a PNG image of about x KB can be used.
  --authorization_type
    optional    string    body    **ALL_USER**: all users
    **ASSIGN_USER**: authorized users
  --catalog_id
    optional    string    body    Category ID.
  --description
    optional    string    body    Description.
  --install_command
    optional    string    body    Installation command (silent installation command).
    Example: ${FILE_PATH} /S.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  --install_info
    optional    string    body    Installation information.
  --install_type
    optional    string    body    Installation method:
    **QUIET_INSTALL**: silent installation
        Installation command (silent installation command), for example, ${FILE_PATH} /S.
    **UNZIP_INSTALL**: installation after decompression
        Example: unzip ${FILE_PATH}
    **GUI_INSTALL**: GUI-based installation
    If **install_type** is set to **QUIET_INSTALL** or **UNZIP_INSTALL**, **install_command** cannot be empty.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  --name
    optional    string    body    Application name. Requirements:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 1 to 128 characters.
  --status
    optional    string    body    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: forbidden to use
  --support_os
    optional    string    body    OS type:
    - **Linux**
    - **Windows**
    - **Other**
  --uninstall_command
    optional    string    body    Uninstallation command (silent uninstallation command).
    Example: msiexec /uninstall ${FILE_PATH} /quiet.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  --version
    optional    string    body    Version number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateUploadedApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateUploadedApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_file_store": {
      "bucket_store": {
        "bucket_file_path": "app-file/xxxx.exe",
        "bucket_name": "wks-appcenter-xxxx"
      },
      "file_link": "https://host-addresss/xxxxx.jpg",
      "store_type": "OBS"
    },
    "app_icon_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAUAAAAFCAYAAACNbyblAAAAHElEQVQI12P4//8 /w38GIAXDIBKE0DHxgljNBAAO9TXL0Y4OHwAAAABJRU5ErkJggg==",
    "authorization_type": "ALL_USER",
    "catalog_id": "xxxx-xxx-xxxx",
    "description": "xxx",
    "install_command": "${FILE_PATH} /S",
    "install_info": "xxxx-xxx-xxxx",
    "install_type": "QUIET_INSTALL",
    "name": "notepad++.exe",
    "status": "NORMAL",
    "support_os": "Windows",
    "uninstall_command": "msiexec /uninstall ${FILE_PATH} /quiet",
    "version": "v1.1.1"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateUploadedApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID.
  tenant_id
    string    Tenant ID.
  name
    string    Application name.
  version
    string    Version number.
  description
    string    Description.
  authorization_type
    string    **ALL_USER**: all users
    **ASSIGN_USER**: authorized users
  app_file_store.store_type
    string    Storage method:
    **OBS**: OBS bucket storage
    **LINK**: external storage. An accessible download URL is used.
  app_file_store.bucket_store.bucket_name
    string    The bucket name is in the format of wks-appcenter-{*project_id*}.
    You need to call the bucket authorization API to authorize access to the bucket.
  app_file_store.bucket_store.bucket_file_path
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
  app_file_store.file_link
    string    Complete file download path.
  app_icon_url
    string    Application icon path.
  install_type
    string    Installation method:
    **QUIET_INSTALL**: silent installation
        Installation command (silent installation command), for example, ${FILE_PATH} /S.
    **UNZIP_INSTALL**: installation after decompression
        Example: unzip ${FILE_PATH}
    **GUI_INSTALL**: GUI-based installation
    If **install_type** is set to **QUIET_INSTALL** or **UNZIP_INSTALL**, **install_command** cannot be empty.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  install_command
    string    Installation command (silent installation command).
    Example: ${FILE_PATH} /S.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  uninstall_command
    string    Uninstallation command (silent uninstallation command).
    Example: msiexec /uninstall ${FILE_PATH} /quiet.
    The predefined variable will use the following value:
    ${FILE_PATH}: local storage path of the application installation package on the desktop
  support_os
    string    OS type:
    - **Linux**
    - **Windows**
    - **Other**
  status
    string    Application status:
    **NORMAL**: normal
    **FORBIDDEN**: forbidden to use
  application_source
    string    Application source:
    **CUSTOM**: uploaded by users
    **SYSTEM**: built-in application
    **MARKET**: market application
  create_time
    string    Application creation time.
  catalog_id
    string    Category ID.
  catalog
    string    Category name.
  install_info
    string    Installation information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "create_time": "2024-12-25T06:58:19.765Z",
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
