# DescribeApplication

This API is used to query application details. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/applications/{{application_instance_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter DescribeApplication --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_account": "8c1eef3a241945f69c3d3a6b0252e783",
  "application_provider_urn": "IdentityCenter:::applicationProvider:custom-saml",
  "application_urn": "IdentityCenter::8c1eef3a241945f69c3dxxxxx:application:ins-36218e5b4c2c0504/apl-e7f30081e5ff428c",
  "assignment_config": {
    "assignment_required": true
  },
  "created_date": 1752041671967,
  "description": "ApplicationStartUrl",
  "instance_urn": "IdentityCenter::8c1eef3a241945f69c3d3axxxxx:instance:ins-36218e5b4c2c0504",
  "name": "ApplicationStartUrl",
  "portal_options": {
    "sign_in_options": {
      "application_url": "",
      "origin": "IDENTITY_CENTER"
    },
    "visibility": "ENABLED",
    "visible": true
  },
  "status": "ENABLED"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
