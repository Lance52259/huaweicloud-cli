# CreateImageSyncRepo

Create an automatic image replication task. New images and image updates can be automatically replicated between regions. Existing images must be manually replicated. For details, see Manually Replicating Images.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --remoteNamespace
    required    string    body    Target organization
  --remoteRegionId
    required    string    body    Target region ID
  --override
    optional    boolean    body    Whether to overwrite. The default value is **false**, which indicates not to overwrite any nonidentical image that has the same name in the target organization.
  --syncAuto
    optional    boolean    body    Automatic replication. The default value is **false**.
```

## Examples

1. Run `hcloud SWR CreateImageSyncRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateImageSyncRepo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "override": true,
    "remoteNamespace": "value",
    "remoteRegionId": "value",
    "syncAuto": true
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR CreateImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
