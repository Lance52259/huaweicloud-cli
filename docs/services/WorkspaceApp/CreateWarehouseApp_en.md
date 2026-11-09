# CreateWarehouseApp

Adds an application to the application repository.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-warehouse/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_category
    required    string    body    Application category.
    **GAME**: game
    **BUSSINESS_INTELLIGENCE**: business intelligence
    **SECURE_STORAGE**: security and storage
    **MULTIMEDIA_AND_CODING**: multimedia and codec
    **PROJECT_MANAGEMENT**: project management
    **PRODUCTIVITY_AND_COLLABORATION**: productivity and collaboration
    **WEB_ADN_APPLICATION**: web page and application development
    **GRAPHIC_DESIGN**: graphic design
    **OTHER**: others.
  --app_name
    required    string    body    Application name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-).
    2. Contains 1 to 64 characters.
  --appfile_store_path
    required    string    body    Storage path of the application in the OBS bucket.
  --os_type
    required    string    body    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  --version_id
    required    string    body    Version number. Requirements:
    1. Consists of visible characters.
    2. Contains 1 to 64 characters.
  --version_name
    required    string    body    Version description. Requirements:
    1. Consists of visible characters.
    2. Contains 1 to 255 characters.
  --app_description
    optional    string    body    Application description in the application repository.
  --app_extended_info.extended_info.{*}
    optional    string    body    Key-value pair mapping of extended information
  --app_file_size
    optional    integer    body    Application file size, in KB.
  --app_icon
    optional    string    body    > - The default size of an image is 8 KB, that is, 1024 x 8 bytes.
    > - If the data format is data, image/png, Base64, or iVBORw0KGgoAAAANS, the actual size is original size x 4/3 + 4 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateWarehouseApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateWarehouseApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_category": "GAME",
    "app_description": "*XX* Software Development Application of *XXX* Company",
    "app_extended_info": {
      "extended_info": {
        "{*}": "value"
      }
    },
    "app_file_size": 366,
    "app_icon": "a2FybWEK",
    "app_name": "Notepad",
    "appfile_store_path": "/28fdsuvj222/notepad++.exe",
    "os_type": "windows",
    "version_id": "3.1.2",
    "version_name": "Test version"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateWarehouseApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application record ID.
  app_id
    string    Application ID.
  tenant_id
    string    Tenant ID.
  app_name
    string    Application name.
  app_category
    string    Application category.
    **GAME**: game
    **BUSSINESS_INTELLIGENCE**: business intelligence
    **SECURE_STORAGE**: security and storage
    **MULTIMEDIA_AND_CODING**: multimedia and codec
    **PROJECT_MANAGEMENT**: project management
    **PRODUCTIVITY_AND_COLLABORATION**: productivity and collaboration
    **WEB_ADN_APPLICATION**: web page and application development
    **GRAPHIC_DESIGN**: graphic design
    **OTHER**: others.
  os_type
    string    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  version_id
    string    Version number.
  version_name
    string    Version name.
  appfile_store_path
    string    Storage path of application files.
  app_file_size
    string    Size of the application file, in KB.
  app_description
    string    Application description.
  appicon_store_path
    string    Storage path of application files.
  create_time
    string    Application creation time.
  modify_time
    string    Application modification time.
  verify_time
    string    Application verification time.
  verify_status
    string    Verification status. Options:
    - **VERIFYING**
    - **VERIFY_PASS**: approved
    - **Verify_FAIL**: rejected.
  verify_comment
    string    Verification comments.
  app_icon
    string    Application icon file.
  app_extended_info.extended_info.{*}
    string    Key-value pair mapping of extended information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_category": "PRODUCTIVITY_AND_COLLABORATION",
  "app_description": "A postman setup exe.",
  "app_file_size": "401",
  "app_icon": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAIAAAACACAYAAADDP*************ABGdBTUEAALGPC/xhBQAAACBjSFJNAAB6JgAAgIQAAPoAAAC",
  "app_id": "694648268205850627",
  "app_name": "Postman",
  "appfile_store_path": "file/Postman.exe",
  "create_time": "2024-05-07T07:16:27.791729999Z",
  "id": "694648268272959491",
  "modify_time": "2024-05-07T07:16:27.791729999Z",
  "os_type": "Windows",
  "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
  "verify_status": "VERIFYING",
  "version_id": "7.9.0.0",
  "version_name": "Canary"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
