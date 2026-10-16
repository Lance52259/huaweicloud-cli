# ShowFlinkJob

This API is used to view details about a Flink job.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/streaming/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    integer    path    Job ID.
```

## Examples

```bash
hcloud DLI ShowFlinkJob --cli-profile=profileName --project_id=value --job_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "job_detail": {
    "create_time": 1578466221525,
    "desc": "",
    "entrypoint_args": null,
    "execution_graph": null,
    "job_config": {
      "checkpoint_enabled": false,
      "checkpoint_interval": 10,
      "checkpoint_mode": "exactly_once",
      "config_url": null,
      "cu_number": 2,
      "dependency_files": [
        "FemaleInfoCollection.jar",
        "ReadFromResource"
      ],
      "dependency_jars": [
        "FemaleInfoCollection.jar",
        "S3aBatchTest.jar"
      ],
      "dirty_data_strategy": null,
      "edge_group_ids": null,
      "entrypoint": "FemaleInfoCollection.jar",
      "executor_cu_number": null,
      "executor_number": null,
      "graph_editor_data": "",
      "graph_editor_enabled": false,
      "idle_state_retention": 3600,
      "log_enabled": false,
      "manager_cu_number": 1,
      "obs_bucket": null,
      "parallel_number": 1,
      "resource_config": {
        "jobmanager_resource_spec": {
          "cpu": 1,
          "memory": "4G"
        },
        "max_slot": 1,
        "parallel_number": 1,
        "taskmanager_resource_spec": {
          "cpu": 1,
          "memory": "4G"
        }
      },
      "resource_config_version": "v1",
      "restart_when_exception": false,
      "root_id": -1,
      "smn_topic": null,
      "udf_jar_url": null
    },
    "job_id": 104,
    "job_type": "flink_jar_job",
    "main_class": null,
    "name": "jptest",
    "project_id": "330e068af1334c9782f4226acc00a2e2",
    "queue_name": "flinktest",
    "run_mode": "exclusive_cluster",
    "savepoint_path": null,
    "sql_body": "",
    "start_time": null,
    "status": "job_init",
    "status_desc": "",
    "update_time": 1578467395713,
    "user_id": "011c99a26ae84a1bb963a75e7637d3fd"
  },
  "message": "Job details queried."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.16001",
  "error_msg": "The job ID does not exist. Provide an available job ID, which can be obtained from the DLI job list."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
