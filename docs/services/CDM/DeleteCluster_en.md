# DeleteCluster

This API is used to delete a cluster.

- Service: CDM (CDM)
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
    required    string    path    Cluster ID
  --keep_last_manual_backup
    required    integer    body    Number of backup log files. Retain the default value **0**.
```

## Examples

```bash
hcloud CDM DeleteCluster --cli-profile=profileName --project_id=value --cluster_id=value --keep_last_manual_backup=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  jobId
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "jobId": "ff8080815e55125a015e552eddba001a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
