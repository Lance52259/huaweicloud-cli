# ExecuteScriptOrCommand

Executes scripts or commands in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/script-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command
    optional    string    body    Command line to be executed. Specify it or **scripts**.
  --command_type
    optional    string    body    Command line type. The value can be **PowerSHELL**, **BAT**, or **SHELL**.
  --execution_timeout
    optional    integer    body    Timeout interval for executing a script, in minute.
  --gray_count
    optional    integer    body    Number of gray resources.
  --gray_fail_threshold
    optional    integer    body    Gray failure threshold. When the threshold is reached, the system stops executing the next batch of scripts. The value is less than the value of **gray_count**.
  --gray_resource_ids.[N]
    optional    array<string>    body    Resource ID.
  --resource_ids.[N]
    optional    array<string>    body    Resource ID.
  --resource_type
    optional    string    body    Resource type, for example, **DESKTOP**.
  --script_ids.[N]
    optional    array<string>    body    Script ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExecuteScriptOrCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExecuteScriptOrCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "string",
    "command_type": "string",
    "execution_timeout": 0,
    "gray_count": 0,
    "gray_fail_threshold": 0,
    "gray_resource_ids": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "resource_type": "string",
    "script_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExecuteScriptOrCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Script execution task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "0000000059071dbc01591661d3990019"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
