# ShowAppRaspSwitchStatus

This API is used to query the status of application protection on a single server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/{{host_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    host id
  --app_type
    optional    string    query    Application type. The value can be:
      - java: Java application protection.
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
hcloud HSS ShowAppRaspSwitchStatus --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Application protection status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **app_install_processing**: The protection is being enabled.
    - **app_protected**: The protection is successful.
    - **app_install_failed**: Protection failed (installation failed).
    - **app_not_configure**: not protected
    - **app_partially_protected**: partially protected
    - **app_all_failed**: Protection failed.
    - **app_uninstall_processing**: uninstalling
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "app_install_processing"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
