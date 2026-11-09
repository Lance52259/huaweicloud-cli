# UpdateInstanceName

This API is used to modify the name of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/{{instance_id}}/modify-name`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --name
    required    string    body    Name of a DDM instance, which: 
    - Can include 4 to 64 characters.
    - Must start with a letter. 
    - Can contain only letters, digits, and hyphens (_).
```

## Examples

```bash
hcloud DDM UpdateInstanceName --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Name of a DDM instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "DDM-test-04"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
