# SyncClusterProtectionEvent

This API is used to synchronize cluster protection events.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/clusters/protection-event-sync`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    optional    string    query    Specifies the cluster ID.
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
```

## Examples

```bash
hcloud HSS SyncClusterProtectionEvent --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  synched
    boolean    Whether the synchronization task is successfully created
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "synched": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
