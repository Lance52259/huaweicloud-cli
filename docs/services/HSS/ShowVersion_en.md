# ShowVersion

This API is used to query the latest version used by a customer.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/billing/version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
hcloud HSS ShowVersion --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version
    string    **Definition**
    Enabled HSS edition.
    **Range**
    The options are as follows:
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version": "hss.version.wtp"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
