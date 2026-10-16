# BatchDeleteRocketMqMigrationTask

This API is used to delete metadata migration tasks in batches.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/metadata/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --task_ids.[N]
    required    array<string>    body    **Definition**
    Tasks to be deleted.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RocketMQ BatchDeleteRocketMqMigrationTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ BatchDeleteRocketMqMigrationTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "task_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ BatchDeleteRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success_task_list.[N]
    array<string>    **Definition**
    List of tasks that are successfully deleted.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success_task_list": [
    "1b8f2c93-8057-4bdd-9be5-5b6883737099",
    "fa89699b-61b9-497d-b1ac-972623f3c0ce"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
