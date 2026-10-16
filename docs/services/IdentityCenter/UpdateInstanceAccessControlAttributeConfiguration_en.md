# UpdateInstanceAccessControlAttributeConfiguration

This API is used to update IAM Identity Center identity storage attributes that can be used with IAM Identity Center instances for ABAC. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/access-control-attribute-configuration`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --instance_access_control_attribute_configuration.access_control_attributes.[N].key
    required    string    body    Name of the attribute associated with the identity in your identity source.
  --instance_access_control_attribute_configuration.access_control_attributes.[N].value.source.[N]
    required    array<string>    body    Value used to map a specified attribute to the identity source.
```

## Examples

1. Run `hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_access_control_attribute_configuration": {
      "access_control_attributes": [
        {
          "key": "value",
          "value": {
            "source": [
              {}
            ]
          }
        }
      ]
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
