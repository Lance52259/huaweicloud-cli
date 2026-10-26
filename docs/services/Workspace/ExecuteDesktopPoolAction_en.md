# ExecuteDesktopPoolAction

Start, stop, restart, and hibernate desktops in batches in a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --op_type
    required    string    body    Operation type.
    -os-start: Starts the computer.
    -os-stop: Shuts down the computer.
    -reboot: Restarts the computer.
    -hibernate: Hibernates the computer.
  --type
    optional    string    body    Execution type. For example, if **type** is set to **HARD** and **op_type** is set to **os-stop**, the computer is forcibly stopped.
    - SOFT: common operation
    - HARD: forcible operation
```

## Examples

```bash
hcloud Workspace ExecuteDesktopPoolAction --cli-profile=profileName --project_id=value --pool_id=value --op_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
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
