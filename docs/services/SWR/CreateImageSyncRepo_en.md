# CreateImageSyncRepo

Create an automatic image replication task. New images and image updates can be automatically replicated between regions. Existing images must be manually replicated. For details, see Manually Replicating Images.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateImageSyncRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateImageSyncRepo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "override": true,
    "remoteNamespace": "string",
    "remoteRegionId": "string",
    "syncAuto": true
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
