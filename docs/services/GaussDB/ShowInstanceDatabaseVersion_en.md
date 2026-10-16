# ShowInstanceDatabaseVersion

This API is used to query the kernel version of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/database-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ShowInstanceDatabaseVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore.current_version
    string    Current database version.
  datastore.current_kernel_version
    string    Current database kernel version.
  datastore.latest_version
    string    Latest database version.
  datastore.latest_kernel_version
    string    Latest database kernel version.
  upgrade_flag
    boolean    Whether the version can be upgraded.
    - **true**: yes
    - **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastore": {
    "current_kernel_version": "2.0.28.15",
    "current_version": "8.0.22",
    "latest_kernel_version": "2.0.42.230600",
    "latest_version": "8.0.22"
  },
  "upgrade_flag": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
