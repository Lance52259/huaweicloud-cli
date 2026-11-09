# ShowInstanceLog

Get task log

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/metadata/tasks/{{task_id}}/{{instance_id}}/log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowInstanceLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowInstanceLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bridge_id": "string",
    "classification_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowInstanceLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
