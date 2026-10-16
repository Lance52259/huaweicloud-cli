# ShowFilePathWhiteDetail

Query the whitelist of sensitive information file paths of an image. (This API has been deprecated.)

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/sensitive/filepath_whitelist`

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
  --file_path
    optional    string    query    **Definition**
    File path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowFilePathWhiteDetail --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  default_path.[N]
    array<string>    **Definition**
    Default path. It cannot be edited.
    **Range**
    The value range is 0 to 20,000.
  customized_path.[N]
    array<string>    **Definition**
    Custom path. It is optional and can be edited.
    **Range**
    The value range is 0 to 20,000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "customized_path": [
    "/csa",
    "/vdsav",
    "/vdsv",
    "/test-hss",
    "/sss",
    "/cs",
    "/opt",
    "/csas1",
    "/csssscsa",
    "/csasssssssssssssss"
  ],
  "default_path": [
    "/usr/*",
    "/lib/*",
    "/lib32/*",
    "/bin/*",
    "/sbin/*",
    "/var/lib/*",
    "/var/log/*",
    "*/node_modules/*/*.md",
    "*/node_modules/*/test/*",
    "*/service/iam/examples_test.go",
    "*/grafana/public/build/*.js"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
