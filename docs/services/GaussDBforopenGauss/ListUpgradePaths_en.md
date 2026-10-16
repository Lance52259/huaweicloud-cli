# ListUpgradePaths

This API is used to query all upgrade paths from the current version to the target version.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/upgrade-paths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --source_version
    required    string    query    **Definition**:
    Engine version of the source instance, for example, 8.210.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --target_version
    optional    string    query    **Definition**:
    Engine version of the target instance, for example, 8.218.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListUpgradePaths --cli-profile=profileName --project_id=value --source_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version_infos.[N].version
    string    **Definition**:
    Service engine version, for example, 8.210.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  version_infos.[N].kernel_version
    string    **Definition**:
    Kernel engine version, for example, 505.2.1.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  version_infos.[N].recommend
    boolean    **Definition**:
    Whether the version is the recommended one.
    **Constraints**:
    N/A
    **Range**:
    true: recommended version.  false: non-recommended version.
    **Default Value**:
    N/A
  version_edges.[N].start_version
    string    **Definition**:
    Source engine version, for example, 3.226.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  version_edges.[N].end_version
    string    **Definition**:
    Target engine version, for example, 8.218.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "version_edges": [
    {
      "end": "8.220.0",
      "start": "3.226.0"
    }
  ],
  "version_infos": [
    {
      "kernel_version": "1",
      "recommended": true,
      "version": "3.226.0"
    },
    {
      "kernel_version": "1",
      "recommend": true,
      "version": "8.220.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
