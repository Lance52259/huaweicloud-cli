# ModifyClusterTimezone

This API is used to modify the timezone of a cluster. This operation modifies the timezone of both the OS and the database. Constraint: Modifying the timezone depends on the guestAgent plugin installed on the cluster. The plugin version must be 8.3.0.202 or later.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/timezone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --cluster_timezone
    optional    string    body    Timezone. Example value: UTC.
```

## Examples

```bash
hcloud DWS ModifyClusterTimezone --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": null,
  "error_msg": null,
  "job_id": "2c9080d08cc99d28018ccd139e942498"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
