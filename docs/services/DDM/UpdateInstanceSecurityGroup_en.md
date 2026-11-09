# UpdateInstanceSecurityGroup

This API is used to modify the security group of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/{{instance_id}}/modify-security-group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --security_group_id
    required    string    body    Security group ID. The default value is the original security group ID. You can change the value as required.
```

## Examples

```bash
hcloud DDM UpdateInstanceSecurityGroup --cli-profile=profileName --project_id=value --instance_id=value --security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_group_id
    string    Security group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group_id": "035b70ed-319b-4086-9fd7-62a2e8548b2e"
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
