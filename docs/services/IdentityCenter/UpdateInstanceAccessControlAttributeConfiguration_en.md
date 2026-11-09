# UpdateInstanceAccessControlAttributeConfiguration

This API is used to update IAM Identity Center identity storage attributes that can be used with IAM Identity Center instances for ABAC. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/access-control-attribute-configuration`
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
  --instance_access_control_attribute_configuration
    required    string    body    Update of ABAC configuration attributes.
  --instance_access_control_attribute_configuration.access_control_attributes.[N].key
    required    string    body    Name of the attribute associated with the identity in your identity source.
  --instance_access_control_attribute_configuration.access_control_attributes.[N].value
    required    string    body    Value used to map a specified attribute to the identity source.
  --instance_access_control_attribute_configuration.access_control_attributes.[N].value.source.[N]
    required    array<string>    body    Value used to map a specified attribute to the identity source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_access_control_attribute_configuration": {
      "access_control_attributes": [
        {
          "key": "string",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter UpdateInstanceAccessControlAttributeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
