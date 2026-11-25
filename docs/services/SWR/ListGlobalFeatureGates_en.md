# ListGlobalFeatureGates

Query global feature gate information

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/feature-gates`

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
hcloud SWR ListGlobalFeatureGates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enableUserDefObs
    boolean    Whether user-defined OBS buckets are supported
  enableEnterprise
    boolean    Whether enterprise projects are supported
  cerAvailable
    boolean    Whether SWR enterprise features are supported
  enableIntranetAccessSwitch
    boolean    Whether to display the button for configuring private network access.
  enableConsoleAgency
    boolean    Whether one-click delegation on the console is supported
  enableV5CustomAgency
    boolean    Whether trusted delegation in the new IAM plane is supported
  agencyName
    string    Agency name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cerAvailable": false,
  "enableEnterprise": false,
  "enableUserDefObs": true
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
