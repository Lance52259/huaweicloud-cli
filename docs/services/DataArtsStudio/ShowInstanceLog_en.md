# ShowInstanceLog

Get task log

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/metadata/tasks/{{task_id}}/{{instance_id}}/log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --instance_id
    required    string    path    instanceId
  --task_id
    required    string    path    taskId
  --bridge_id
    required    string    body    bridge id
  --classification_id
    optional    string    body    classification id
```

## Examples

1. Run `hcloud DataArtsStudio ShowInstanceLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowInstanceLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bridge_id": "value",
    "classification_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowInstanceLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable_bridge
    boolean    enable bridge mode
  enable_profile
    boolean    enable the configuration
  enable_classification
    boolean    enable classification
  bridge_status
    string    bridge status
  profile_status
    string    profile status
  classification_status
    string    classification status
  bridge_job_log
    string    bridge job log
  profile_job_log
    string    profile job log
  classification_job_log
    string    classification job log
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bridge_job_log": "Start DLI Bridge Job.",
  "bridge_status": "success",
  "classification_job_log": null,
  "classification_status": null,
  "enable_bridge": true,
  "enable_classification": false,
  "enable_profile": false,
  "profile_job_log": null,
  "profile_status": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
