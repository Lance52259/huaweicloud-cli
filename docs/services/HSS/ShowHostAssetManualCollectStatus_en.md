# ShowHostAssetManualCollectStatus

This API is used to query the asset fingerprint collection status of a single server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/manual-collect/{{type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    - **web-app**: web application
    - **web-service**: web service
    - **web-framwork**: web framework
    - **web-site**: website
    - **midware**: middleware
    - **database**: database
    - **kernel-module**: kernel module
    
    **Default Value**
    N/A
  --host_id
    required    string    query    **Definition**
    Server ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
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
hcloud HSS ShowHostAssetManualCollectStatus --cli-profile=profileName --project_id=value --type=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scan_status
    string    **Definition**
    Linux System
    **Range**
    - **neverscan**: never scanned
    - **scanning**: scanning
    - **scanned**: The scan is complete.
    - **failed**: The scan failed.
    - **longscanning**: The scan timed out.
  scanned_time
    integer    **Definition**
    Time when the check was completed.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scan_status": "scanned",
  "scanned_time": 1743609707401
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
