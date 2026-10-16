# UpgradeDatabaseVersion

This API is used to upgrade the database patch version.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --is_delayed
    optional    boolean    body    **Definition**
    Whether the instance is automatically upgraded during the maintenance window.
    **Constraints**
    N/A
    **Range**
    - true: The instance will be upgraded during the specified maintenance window.
    - false: The instance will be upgraded immediately.
    **Default Value**
    false
  --upgrade_mode
    optional    string    body    **Definition**
    Upgrade mode.
    **Constraints**
    N/A
    **Range**
    - minimized_interrupt_time: The upgrade with the shortest interruption time is preferred. In this mode, the upgrade has little impact on services.
    - minimized_upgrade_time: The upgrade with the shortest upgrade time is preferred.
    **Default Value**
    minimized_interrupt_time
```

## Examples

```bash
hcloud DDS UpgradeDatabaseVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**
    Task ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "55e166d2-83ad-425f-b887-3503de03dc9b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
