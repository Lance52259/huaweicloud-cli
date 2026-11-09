# ListDatabaseAvailableVersions

Query Available Database version

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/database-version/available-versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
```

## Examples

```bash
hcloud DDM ListDatabaseAvailableVersions --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current_favored_version
    string    Preferred version of the current series. For example, the preferred version of the 3.0.8 series is 3.0.8.5.
  current_version
    string    Current version
  latest_version
    string    Latest version
  previous_version
    string    Previous version of the current instance.
  versions.[N]
    array<string>    Available version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_favored_version": "3.0.8.5",
  "current_version": "3.0.8.5",
  "latest_version": "3.1.3.0",
  "previous_version": "3.0.8.3",
  "versions": [
    "3.1.3.0",
    "3.1.0.7"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
