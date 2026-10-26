# ListAsyncTaskStatus

Obtain current cluster agency switch task status

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/async_task_status/update_ecs_agency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ListAsyncTaskStatus/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  Status
    string    Obtain agency switch task status 
    - running:agency switch task is running
    - success:agency switch task is success
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "Status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
