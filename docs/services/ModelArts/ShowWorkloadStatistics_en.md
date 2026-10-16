# ShowWorkloadStatistics

This API is used to obtain job statistics of a dedicated resource pool. This API is used when you need to obtain the job running information, resource usage, or job status distribution of a dedicated resource pool. Before using this API, ensure that the dedicated resource pool exists and you have the required permissions (such as administrator permissions or resource management permissions). After the API is called, the system returns the job statistics of the dedicated resource pool, including the total number of jobs, number of running jobs, number of completed jobs, and resource usage. If the dedicated resource pool does not exist, the user does not have the operation permission, or the resource pool is unavailable, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/statistics/pools/{{pool_name}}/workloads`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool to which the job belongs.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowWorkloadStatistics --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statistics.total
    integer    **Definition**: Number of statistics lists.
    **Range**: N/A
  statistics.items.[N].type
    string    **Definition**: Job type.
    **Range**
    - **train**: training job
    - **infer**: inference job
    - **notebook**: notebook job
  statistics.items.[N].total
    integer    **Definition**: Number of jobs.
    **Range**: N/A
  statistics.items.[N].status.Queue
    integer    **Definition**: Number of queuing jobs.
    **Range**: N/A
  statistics.items.[N].status.Pending
    integer    **Definition**: Number of pending jobs.
    **Range**: N/A
  statistics.items.[N].status.Abnormal
    integer    **Definition**: Number of abnormal jobs.
    **Range**: N/A
  statistics.items.[N].status.Terminating
    integer    **Definition**: Number of jobs being terminated.
    **Range**: N/A
  statistics.items.[N].status.Creating
    integer    **Definition**: Number of jobs being created.
    **Range**: N/A
  statistics.items.[N].status.Running
    integer    **Definition**: Number of running jobs.
    **Range**: N/A
  statistics.items.[N].status.Completed
    integer    **Definition**: Number of completed jobs.
    **Range**: N/A
  statistics.items.[N].status.Terminated
    integer    **Definition**: Number of terminated jobs.
    **Range**: N/A
  statistics.items.[N].status.Failed
    integer    **Definition**: Number of jobs that fail to be executed.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
