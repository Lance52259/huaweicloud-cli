# ListRegistryStatistics

This API is used to query statistics of an image repository.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/registries/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --registry_type
    optional    string    query    **Definition**
    Image repository type. If this parameter is not specified, all types are returned by default. To query multiple types, separate them with commas (,).
    **Range**
    - Harbor harbor
    - Jfrog jfrog
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Other**: other repository
```

## Examples

```bash
hcloud HSS ListRegistryStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fail_num
    integer    **Definition**
    Number of access exceptions.
    **Range**
    0-100
  success_num
    integer    **Definition**
    Number of successful accesses.
    **Range**
    0-100
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_num": 1,
  "success_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
