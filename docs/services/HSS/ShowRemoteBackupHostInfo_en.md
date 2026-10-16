# ShowRemoteBackupHostInfo

This API is used to query information about the remote backup server, including its name, address, port number, backup path, and status.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/wtp/{{host_id}}/backup-host`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Server ID.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowRemoteBackupHostInfo --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_addr
    string    Address of the remote backup server, including the IP address and port number.
  backup_host_id
    string    ID of the remote backup server
  backup_host_name
    string    Name of the remote backup server
  remote_backup
    boolean    **Definition**
    Whether remote backup is enabled on the server.
    **Range**
    - **true**: Remote backup is enabled.
    - **false**: Remote backup is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_addr": "192.168.1.2:8080",
  "backup_host_id": "96ae7317-b5c4-4bc8-aa90-eda53f23e99e",
  "backup_host_name": "test",
  "remote_backup": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
