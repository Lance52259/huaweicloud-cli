# DeleteClusterPort

This API is used to delete a cluster port.
> The port may have been modified by the tenant and used for other services. Therefore, there are several options for deletion. For details, see the parameter description.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --id
    required    string    path    Port ID.
  --type
    required    string    query    **DELETE_DB**: Only records in the CPCS database are deleted.
    **TRY_DELETE**: If the **wrong** field of the deleted port is **false**, the ELB resource is deleted. In other cases, only the database is deleted.
    **FORCE_DELETE**: The CPCS database and ELB resources are deleted.
```

## Examples

```bash
hcloud CPCS DeleteClusterPort --cli-profile=profileName --project_id=value --cluster_id=value --id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  delete_tenant_resource
    string    Resource deletion result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_tenant_resource": "true"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
