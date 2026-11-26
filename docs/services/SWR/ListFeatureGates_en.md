# ListFeatureGates

Query feature gate information

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/feature-gates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
```

## Examples

```bash
hcloud SWR ListFeatureGates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enableDomainName
    boolean    Whether domain management is enabled
  enableCombinationRetention
    boolean    Whether multiple rules are supported in retention policies
  enableArtifactScanning
    boolean    Whether artifact scans are enabled.
  enableArtifactGc
    boolean    Whether artifact cleanup is supported.
  enableRepositoryTag
    boolean    Whether the repository supports tags
  enableNamespaceTag
    boolean    Whether tags can be passed when creating a namespace and whether namespace lists can be filtered by tags
  enableArtifactMetadata
    boolean    Whether the Manifest information of artifacts can be queried
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enableCombinationRetention": false,
  "enableDomainName": true
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
