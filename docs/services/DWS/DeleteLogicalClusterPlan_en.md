# DeleteLogicalClusterPlan

This interface is used to delete a schedule for adding or deleting a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans/{{plan_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --plan_id
    required    string    path    Scheduled Add/Delete Plan ID.
```

## Examples

```bash
hcloud DWS DeleteLogicalClusterPlan --cli-profile=profileName --project_id=value --cluster_id=value --plan_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "DWS.0000",
  "error_msg": "Request successfully processed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
