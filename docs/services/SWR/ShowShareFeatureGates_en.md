# ShowShareFeatureGates

Querying Service Feature Status

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/projects/{{project_id}}/feature-gates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud SWR ShowShareFeatureGates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enable_experience
    boolean    Whether the experience center is enabled.
  enable_hss_service
    boolean    Whether interconnection with HSS is enabled.
  enable_image_scan
    boolean    Whether image scanning is enabled.
  enable_sm3
    boolean    Whether SM algorithms are enabled.
  enable_image_sync
    boolean    Whether image synchronization is enabled.
  enable_cci_service
    boolean    Whether interconnection with CCI is enabled.
  enable_image_label
    boolean    Whether image tagging is enabled.
  enable_pipeline
    boolean    Whether pipeline is enabled.
  enable_authorization_token
    boolean    Whether to support enhanced temporary login instructions. When set to true, the front-end can choose to obtain enhanced login instructions when acquiring login instructions.
  enable_resource
    boolean    Whether to support mirror resources. When set to true, the front-end interface displays the Mirror Resources tab, allowing users to view the mirror center.
  enable_list_v3
    boolean    Whether list v3 api is enabled
  enable_image_quota
    boolean    Whether to enable image quotas
  enable_cosign_signature
    boolean    Whether the image signature relationship is displayed.
  enable_enterprise_edition_link
    boolean    Whether the link to SWR Enterprise Edition is supported. If the value is set to true, the entry to SWR Enterprise Edition is displayed for cross-tenant or cross-region image replication.
  enable_customize_validity_period
    boolean    Whether the validity period can be customized.
  swr_util_download_url
    string    Download address of the swr-utils client. This parameter is used to display the tool download entry on the frontend.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_authorization_token": false,
  "enable_cci_service": false,
  "enable_cosign_signature": true,
  "enable_customize_validity_period": true,
  "enable_enterprise_edition_link": false,
  "enable_experience": false,
  "enable_hss_service": false,
  "enable_image_label": false,
  "enable_image_quota": true,
  "enable_image_scan": true,
  "enable_image_sync": true,
  "enable_list_v3": true,
  "enable_pipeline": false,
  "enable_resource": false,
  "enable_sm3": true,
  "swr_util_download_url": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
