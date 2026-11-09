# CreateEnvironmentV2

In actual production, an API provider may have multiple environments, such as the development, test, and production environments. Users can publish APIs to an environment for callers to invoke.

 The API version, request address, and even request message may vary depending on the environment. For example, the v1.0 version of an API is a stable version and is published to the production environment. At the same time, the API is in iteration. The v1.1 version is the version delivered to the test personnel for testing and is published to the test environment. Concurrently, the development team is developing the v1.2 version, which can be published to the development environment for self-test.


 To address such needs, ROMA Connect APIC provides the multi-environment management function to allow tenants to maximize the simulation of actual scenarios and access ROMA Connect APIC with low costs.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/envs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --name
    required    string    body    Environment name, which can contain only letters, digits, and underscores (_), and must start with a letter.
  --remark
    optional    string    body    Description.
     > Characters must be encoded using UTF-8 or Unicode.
```

## Examples

```bash
hcloud ROMA CreateEnvironmentV2 --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  create_time
    string    Creation time.
  id
    string    Environment ID.
  name
    string    Environment name.
  remark
    string    Description.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": "2020-07-31T06:41:43.511347628Z",
  "env_id": "7a1ad0c350844ee69479b47df9a881cb",
  "name": "DEV",
  "remark": "Development environment"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
