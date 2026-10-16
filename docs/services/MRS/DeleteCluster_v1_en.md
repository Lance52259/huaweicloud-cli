# DeleteCluster

This API is used to delete a cluster after data processing and analysis are completed or the cluster is abnormal. This API is compatible with Sahara.

 Clusters in any of the following states cannot be deleted:
 - scaling-out: The cluster is being scaled out.
 - scaling-in: The cluster is being scaled in.
 - starting: The cluster is being started.
 - terminating: The cluster is being terminated.
 - terminated: The cluster has been terminated.
 - failed: The cluster failed.

- Service: MRS (MRS)
- API Version: v1
- Request: `DELETE /v1.1/{{project_id}}/clusters/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS DeleteCluster/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
