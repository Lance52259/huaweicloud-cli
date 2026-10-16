# DeleteDwsCluster

This API is used to delete a cluster. After a cluster is deleted, all resources of the cluster will be released, including customer data. For data security, create a snapshot for the cluster before deleting it.

- Service: DWS (DWS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/clusters/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --keep_last_manual_backup
    optional    string    query    Number of snapshots to retain for the cluster.
  --release_eip_type
    optional    string    query    Whether to release the EIP bound to the cluster. The default value is NO_RELEASE, indicating that the bound EIP will not be released. - NO_RELEASE: The bound EIP will not be released. - RELEASE_BINDING: The bound EIP will be released.
```

## Examples

```bash
hcloud DWS DeleteDwsCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "g6aa82ba1fc9748389b613e8da13e2fe9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
