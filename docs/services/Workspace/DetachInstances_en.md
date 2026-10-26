# DetachInstances

Unbinds a desktop from a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/detach`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID list, which cannot be empty. Desktops in the hibernated state cannot be unbound.
  --shutoff_after_detach
    optional    boolean    body    Whether to shut down the desktop after unbinding.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace DetachInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DetachInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "shutoff_after_detach": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace DetachInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_operation_list.[N].desktop_id
    string    Desktop ID.
  failed_operation_list.[N].desktop_name
    string    Desktop name.
  failed_operation_list.[N].error_code
    string    Error code.
  failed_operation_list.[N].error_msg
    string    Cause of the operation failure.
  job_id
    string    Task ID. For desktops in a desktop pool, the specific value of **job_id** is returned. For common desktops, the value of this parameter is empty.
  success_job_ids.[N]
    array<string>    Job IDs of successful internal service operations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_operation_list": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
