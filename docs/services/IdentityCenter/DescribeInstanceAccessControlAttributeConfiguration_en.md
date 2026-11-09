# DescribeInstanceAccessControlAttributeConfiguration

This API is used to return IAM Identity Center identity storage attributes that are used with ABAC of a specified IAM Identity Center instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/access-control-attribute-configuration`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter DescribeInstanceAccessControlAttributeConfiguration --cli-profile=profileName --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_access_control_attribute_configuration
    string    List of IAM Identity Center identity source attributes that have been added to the ABAC configuration.
  instance_access_control_attribute_configuration.access_control_attributes.[N].key
    string    Name of the attribute associated with the identity in your identity source.
  instance_access_control_attribute_configuration.access_control_attributes.[N].value
    string    Value used to map a specified attribute to the identity source.
  instance_access_control_attribute_configuration.access_control_attributes.[N].value.source.[N]
    array<string>    Value used to map a specified attribute to the identity source.
  status
    string    Status of ABAC attribute configuration.
  status_reason
    string    Details about the current state of a specified attribute.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_access_control_attribute_configuration": {
    "access_control_attributes": [
      {
        "key": "email",
        "value": {
          "source": [
            "${path:emails[primary eq true].value}"
          ]
        }
      },
      {
        "key": "displayName",
        "value": {
          "source": [
            "${path:displayName}"
          ]
        }
      }
    ]
  },
  "status": "ENABLED",
  "status_reason": null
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
