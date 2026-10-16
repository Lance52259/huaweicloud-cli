# ShowShareFeatureGates

Querying Service Feature Status

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/projects/{{project_id}}/feature-gates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud SWR ShowShareFeatureGates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
