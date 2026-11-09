# ListApplicationTemplates

This API is used to list application templates. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/application-templates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_id
    required    string    query    Application ID. Its prefix is **app-**.
```

## Examples

```bash
hcloud IdentityCenter ListApplicationTemplates --cli-profile=profileName --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_templates.[N].application
    string    Display information of an application template.
  application_templates.[N].application.application_id
    string    Application ID. Its prefix is **app-**.
  application_templates.[N].application.display
    string    Display information of an application.
  application_templates.[N].application.display.description
    string    Application description.
  application_templates.[N].application.display.display_name
    string    Application display name.
  application_templates.[N].application.display.icon
    string    Application icon.
  application_templates.[N].application.application_type
    string    Application type.
  application_templates.[N].response_config
    string    Application attribute configuration.
  application_templates.[N].response_config.properties.{*}.source.[N]
    array<string>    Attribute mapping value.
  application_templates.[N].response_config.subject
    string    Subject attribute mapping configuration.
  application_templates.[N].response_config.subject.source.[N]
    array<string>    Attribute mapping value.
  application_templates.[N].response_config.relay_state
    string    Relay state.
  application_templates.[N].response_config.ttl
    string    Session expiration time.
  application_templates.[N].response_schema_config
    string    Mapping configuration of application attributes.
  application_templates.[N].response_schema_config.properties.{*}.attr_name_format
    string    Additional attribute format.
  application_templates.[N].response_schema_config.properties.{*}.include
    string    Included or not.
  application_templates.[N].response_schema_config.subject
    string    Schema configuration for subject attribute mapping.
  application_templates.[N].response_schema_config.subject.name_id_format
    string    NameID format.
  application_templates.[N].response_schema_config.subject.include
    string    Included or not.
  application_templates.[N].response_schema_config.supported_name_id_formats.[N]
    array<string>    Subject NameID format supported by an application.
  application_templates.[N].sso_protocol
    string    Supported protocols.
  application_templates.[N].security_config
    string    Certificate configuration.
  application_templates.[N].security_config.ttl
    string    Certificate expiration time.
  application_templates.[N].service_provider_config
    string    Service provider configuration.
  application_templates.[N].service_provider_config.audience
    string    SAML audience.
  application_templates.[N].service_provider_config.require_request_signature
    boolean    Whether a signature is required.
  application_templates.[N].service_provider_config.consumers.[N].binding
    string    SAML transmission protocol.
  application_templates.[N].service_provider_config.consumers.[N].default_value
    boolean    Whether the recipient is the default recipient.
  application_templates.[N].service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_templates.[N].service_provider_config.start_url
    string    Application startup URL.
  application_templates.[N].template_id
    string    Unique ID of an application template.
  application_templates.[N].template_version
    string    Application template version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_templates": [
    {
      "application": {
        "application_id": "app-ff1258a63a4a263f",
        "application_type": "",
        "display": {
          "description": "Custom SAML 2.0 application",
          "display_name": "Custom SAML 2.0 application",
          "icon": ""
        }
      },
      "response_config": {
        "properties": {},
        "relay_state": null,
        "subject": null,
        "ttl": "PT1H"
      },
      "response_schema_config": {
        "properties": {},
        "subject": null,
        "supported_name_id_formats": null
      },
      "security_config": {
        "ttl": null
      },
      "service_provider_config": {
        "audience": null,
        "consumers": null,
        "require_request_signature": false,
        "start_url": null
      },
      "sso_protocol": "SAML",
      "template_id": "tpl-88f215b39bfc7575",
      "template_version": "1"
    }
  ]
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
