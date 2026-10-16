# ShowSingleJobExe

This API is used to query information about a specified job in an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions/{{job_execution_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --job_execution_id
    required    string    path    Job ID. For details on how to obtain the list of job IDs, see [Obtaining a Job ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ShowSingleJobExe/v2 --cli-profile=profileName --project_id=value --cluster_id=value --job_execution_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_detail": {
    "app_id": "application_1564622673393_0007",
    "arguments": "[--class, org.apache.spark.examples.SparkPi, --driver-memory, 512MB, --num-executors, 1, --executor-cores, 1, --master, yarn-cluster, s3a://obs-test/jobs/spark/spark-examples_2.11-2.1.0.jar, 10000]",
    "elapsed_time": 86113,
    "finished_time": 1564626664930,
    "job_id": "431b135e-c090-489f-b1db-0abe3822b855",
    "job_name": "pyspark1",
    "job_progress": 100,
    "job_result": "SUCCEEDED",
    "job_state": "FINISHED",
    "job_type": "SparkSubmit",
    "launcher_id": "application_1564622673393_0006",
    "properties": "{}",
    "queue": "default",
    "started_time": 1564626578817,
    "submitted_time": 1564626561541,
    "user": "xxxx"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "0162",
  "error_msg": "Failed to query the job"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
