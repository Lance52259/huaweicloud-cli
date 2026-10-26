# BatchRunDesktops

Starts, shuts down, hibernates, and restarts desktops in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop IDs.
  --op_type
    required    string    body    Operation type.
    - os-start: starting the computer
    - reboot: restarting the computer
    - os-stop: shutting down the computer
    - os-hibernate: hibernating the computer
  --type
    optional    string    body    SOFT: common operation; HARD: forcible operation. For example, if **type** is set to **HARD** and **op_type** is set to **os-stop**, the computer is forcibly stopped.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchRunDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchRunDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "op_type": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchRunDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    API response base class, which is used for the response **200** of former APIs and is not included in documents.
  failed_operation_list.[N].desktop_id
    string    Desktop ID.
  failed_operation_list.[N].desktop_name
    string    Desktop name.
  failed_operation_list.[N].error_code
    string    Error code.
  failed_operation_list.[N].error_msg
    string    Cause of the operation failure.
  job_id
    string    Specifies the task ID. This parameter is returned when the cold migration starts.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
