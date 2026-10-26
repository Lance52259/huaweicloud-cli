# ListDesktopOperations

Queries key desktop events.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/screen-records/{{record_id}}/os-operations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    required    string    path    UUID of a screen recording record.
  --event_data
    optional    string    query    Event content.
  --event_id
    optional    string    query    Event ID.
    - **APP_START**: application startup
    - **APP_STOP**: application termination
    - **APP_CRASH**: abnormal application exit
    - **APP_HANG**: no application response
    - **APP_INSTALL**: application installation
    - **APP_UNINSTALL**: application uninstallation
    - **FILE_CREATE**: file creation
    - **FILE_DELETE**: file deletion
    - **FILE_RENAME**: file renaming
    - **HDP_FILE**: file redirection
    - **HDP_USB**: USB device insertion or removal
    - **HDP_CLIPBOARD**: clipboard operation
    - **HDP_INPUTIDLE**: idle
    - **HDP_PRINT**: file printing
  --event_level
    optional    string    query    Event severity.
    - **INFO**: Information
    - **ALARM**: Alarm
    - **ERROR**: Error
  --event_type
    optional    string    query    Event type.
    - **APP**: application monitoring
    - **FILE**: file monitoring
    - **REG**: registry monitoring
    - **HDP**: protocol behavior monitoring
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopOperations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopOperations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "record_id": "value"
  },
  "query": {
    "event_data": "value",
    "event_id": "value",
    "event_level": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operations.[N].id
    string    Primary key UUID.
  operations.[N].project_id
    string    Project ID.
  operations.[N].desktop_id
    string    Desktop ID.
  operations.[N].screen_record_id
    string    Screen recording record ID.
  operations.[N].username
    string    Username.
  operations.[N].event_type
    string    Event type.
    - **APP**: application monitoring
    - **FILE**: file monitoring
    - **REG**: registry monitoring
    - **HDP**: protocol behavior monitoring
  operations.[N].event_level
    string    Event severity.
    - **INFO**: Information
    - **ALARM**: Alarm
    - **ERROR**: Error
  operations.[N].event_id
    string    Event ID.
    - **APP_START**: application startup
    - **APP_STOP**: application termination
    - **APP_CRASH**: abnormal application exit
    - **APP_HANG**: no application response
    - **APP_INSTALL**: application installation
    - **APP_UNINSTALL**: application uninstallation
    - **FILE_CREATE**: file creation
    - **FILE_DELETE**: file deletion
    - **FILE_RENAME**: file renaming
    - **HDP_FILE**: file redirection
    - **HDP_USB**: USB device insertion or removal
    - **HDP_CLIPBOARD**: clipboard operation
    - **HDP_INPUTIDLE**: idle
    - **HDP_PRINT**: file printing
  operations.[N].event_data
    string    Event content.
  operations.[N].operation_time
    string    Operation time (2024-10-15T11:04:41.263Z).
  operations.[N].relative_start_time
    integer    Time (in seconds) relative to the video start time.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operations": [
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315958",
      "event_data": "WeLink is started.",
      "event_id": "APP_START",
      "event_level": "Information",
      "event_type": "APP",
      "id": "8ac225c2781f230a01781f29b2e7xxxx",
      "operation_time": "2024-03-12 12:02:01",
      "relative_start_time": 16,
      "screen_record_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b31111",
      "username": "chenxxx"
    },
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
      "event_data": "File deletion",
      "event_id": "FILE_DELETE",
      "event_level": "Error",
      "event_type": "FILE",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "operation_time": "2024-03-12 12:02:01",
      "relative_start_time": 16,
      "screen_record_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b32222",
      "username": "wanghaha"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
