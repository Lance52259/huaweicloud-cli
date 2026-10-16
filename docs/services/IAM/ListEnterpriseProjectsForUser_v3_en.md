# ListEnterpriseProjectsForUser

This API is used to query the enterprise projects associated with an IAM user.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-PERMISSION/users/{{user_id}}/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID.
```

## Examples

```bash
hcloud IAM ListEnterpriseProjectsForUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enterprise-projects.[N].projectId
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise-projects": [
    {
      "projectId": "dd87a1a8-8602-45a8-8145-393af4c950dd"
    },
    {
      "projectId": "dd87a1a8-8602-45a8-8145-393af4c950dd"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find user: 0227eaa080337c1f6ec014394a20a3."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
