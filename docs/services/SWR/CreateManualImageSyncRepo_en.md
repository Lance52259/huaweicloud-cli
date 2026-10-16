# CreateManualImageSyncRepo

Existing images must be manually replicated. Check whether image replication succeeded using the following two ways: 1. If the response status code is 200 and no errors are reported, the image replication succeeded. 2. Use the SWR console or call the API of querying image repository information, if the replicated image tag exists in the target organization of the target region, the image replication succeeded.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --imageTag.[N]
    required    array<string>    body    Tag
  --remoteNamespace
    required    string    body    Target organization
  --remoteRegionId
    required    string    body    Target region ID
  --override
    optional    boolean    body    Whether to overwrite. The default value is **false**, which indicates not to overwrite any nonidentical image that has the same name in the target organization.
```

## Examples

1. Run `hcloud SWR CreateManualImageSyncRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateManualImageSyncRepo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "imageTag": [
      {}
    ],
    "override": true,
    "remoteNamespace": "value",
    "remoteRegionId": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR CreateManualImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "string"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
