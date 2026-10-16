# ListImageScanPolicy

This API is used to obtain scan policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/scanner-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    Policy type.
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
  --global_image_type
    optional    string    query    Image type.
    - **local**: local image
    - **registry**: repository image
```

## Examples

```bash
hcloud HSS ListImageScanPolicy --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_all
    boolean    Scan all images. | true: Scan all images. false: Scan a specified image.
  enabled
    boolean    Scheduled scan policy switch
  scan_cycle
    integer    Scheduled scanning period | 3 Every three days 7 Every week 14 Every two weeks
  scan_scope
    integer    Scanning risk type | 0: none; 0x0fffff: all; 0x0f0000: vulnerability; 0x00f000: baseline check; 0x000f00: malicious file; 0x0000f0: sensitive information; 0x00000f: software compliance
  rate_limit
    integer    Scanning speed limit, unit: per hour | 0: not limited
  time_scope
    integer    Time range unit: day | 0: all images 1 3 7
  total_registry_num
    integer    Total number of image repositories
  registry_list.[N].is_selected
    boolean    Selected or Not
  registry_list.[N].registry_name
    string    Image repository name.
  registry_list.[N].registry_id
    string    Image repository ID.
  registry_list.[N].registry_type
    string    Image repository type | SwrPrivate: SWR private SwrShared: SWR shared SwrEnterprise: SWR enterprise Harbor: Harbor repository Jfrog: jfrog repository Other: other repositories
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": false,
  "is_all": false,
  "rate_limit": 10,
  "registry_list": [
    {
      "is_selected": false,
      "registry_id": "id",
      "registry_name": "test1",
      "registry_type": "SwrPrivate"
    }
  ],
  "scan_cycle": 3,
  "scan_scope": 0,
  "time_scope": 1,
  "total_registry_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
