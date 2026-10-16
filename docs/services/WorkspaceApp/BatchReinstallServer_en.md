# BatchReinstallServer

Rebuilds servers in batches.
> - When a server goes abnormal and cannot be restored, or goes down after running for a long time, the server can be rebuilt with the original image. This operation will clear the system disk data.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/actions/batch-reinstall`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_ids.[N]
    optional    array<string>    body    Application streaming server IDs.
  --update_access_agent
    optional    boolean    body    Whether to automatically upgrade the HDA.
```

## Examples

1. Run `hcloud WorkspaceApp BatchReinstallServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchReinstallServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "server_ids": [
      {}
    ],
    "update_access_agent": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchReinstallServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].server_id
    string    Server ID.
  items.[N].job_id
    string    Task ID.
  items.[N].error_code
    string    Error code of a failure.
  items.[N].error_message
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "error_code": "",
      "error_message": "",
      "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    },
    {
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "job_id": "",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
