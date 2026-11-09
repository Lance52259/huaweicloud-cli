# CreateApplicationInstance

This API is used to create an application instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/application-instances`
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
  --name
    required    string    body    Application instance UUID.
  --template_id
    required    string    body    Application template ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter CreateApplicationInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter CreateApplicationInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "string",
    "template_id": "string"
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter CreateApplicationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  application_instance
    string    Application instance.
  application_instance.active_certificate
    string    Activated certificates.
  application_instance.active_certificate.algorithm
    string    Certificate generation algorithm.
  application_instance.active_certificate.certificate
    string    Application certificate.
  application_instance.active_certificate.certificate_id
    string    Application certificate ID.
  application_instance.active_certificate.expiry_date
    integer    Certificate expiration time.
  application_instance.active_certificate.status
    string    Certificate status.
  application_instance.active_certificate.key_size
    string    Key size.
  application_instance.active_certificate.issue_date
    integer    Certificate generation time.
  application_instance.display
    string    Display information of an application.
  application_instance.display.description
    string    Application description.
  application_instance.display.display_name
    string    Application display name.
  application_instance.display.icon
    string    Application icon.
  application_instance.identity_provider_config
    string    Identity provider configuration.
  application_instance.identity_provider_config.issuer_url
    string    Identity provider issuer.
  application_instance.identity_provider_config.metadata_url
    string    Identity provider metadata.
  application_instance.identity_provider_config.remote_login_url
    string    Remote login link of the identity provider.
  application_instance.identity_provider_config.remote_logout_url
    string    Remote logout link of the identity provider
  application_instance.application_instance_id
    string    Unique ID of an application instance.
  application_instance.name
    string    Application UUID.
  application_instance.visible
    boolean    Whether an application is visible on the user portal.
  application_instance.response_config
    string    Application attribute configuration.
  application_instance.response_config.properties.{*}.source.[N]
    array<string>    Attribute mapping value.
  application_instance.response_config.subject
    string    Subject attribute mapping configuration.
  application_instance.response_config.subject.source.[N]
    array<string>    Attribute mapping value.
  application_instance.response_config.relay_state
    string    Relay state.
  application_instance.response_config.ttl
    string    Session expiration time.
  application_instance.response_schema_config
    string    Configuration for application schema attribute mapping.
  application_instance.response_schema_config.properties.{*}.attr_name_format
    string    Additional attribute format.
  application_instance.response_schema_config.properties.{*}.include
    string    Included or not.
  application_instance.response_schema_config.subject
    string    Schema configuration for subject attribute mapping.
  application_instance.response_schema_config.subject.name_id_format
    string    NameID format.
  application_instance.response_schema_config.subject.include
    string    Included or not.
  application_instance.response_schema_config.supported_name_id_formats.[N]
    array<string>    Subject NameID format supported by an application.
  application_instance.security_config
    string    Certificate configuration.
  application_instance.security_config.ttl
    string    Certificate expiration time.
  application_instance.status
    string    Application instance status.
  application_instance.template
    string    Information about the template that an application depends on.
  application_instance.template.application
    string    Display information of an application template.
  application_instance.template.application.application_id
    string    Application ID. Its prefix is **app-**.
  application_instance.template.application.display
    string    Display information of an application.
  application_instance.template.application.display.description
    string    Application description.
  application_instance.template.application.display.display_name
    string    Application display name.
  application_instance.template.application.display.icon
    string    Application icon.
  application_instance.template.application.application_type
    string    Application type.
  application_instance.template.response_config
    string    Application attribute configuration.
  application_instance.template.response_config.properties.{*}.source.[N]
    array<string>    Attribute mapping value.
  application_instance.template.response_config.subject
    string    Subject attribute mapping configuration.
  application_instance.template.response_config.subject.source.[N]
    array<string>    Attribute mapping value.
  application_instance.template.response_config.relay_state
    string    Relay state.
  application_instance.template.response_config.ttl
    string    Session expiration time.
  application_instance.template.response_schema_config
    string    Mapping configuration of application attributes.
  application_instance.template.response_schema_config.properties.{*}.attr_name_format
    string    Additional attribute format.
  application_instance.template.response_schema_config.properties.{*}.include
    string    Included or not.
  application_instance.template.response_schema_config.subject
    string    Schema configuration for subject attribute mapping.
  application_instance.template.response_schema_config.subject.name_id_format
    string    NameID format.
  application_instance.template.response_schema_config.subject.include
    string    Included or not.
  application_instance.template.response_schema_config.supported_name_id_formats.[N]
    array<string>    Subject NameID format supported by an application.
  application_instance.template.sso_protocol
    string    Supported protocols.
  application_instance.template.security_config
    string    Certificate configuration.
  application_instance.template.security_config.ttl
    string    Certificate expiration time.
  application_instance.template.service_provider_config
    string    Service provider configuration.
  application_instance.template.service_provider_config.audience
    string    SAML audience.
  application_instance.template.service_provider_config.require_request_signature
    boolean    Whether a signature is required.
  application_instance.template.service_provider_config.consumers.[N].binding
    string    SAML transmission protocol.
  application_instance.template.service_provider_config.consumers.[N].default_value
    boolean    Whether the recipient is the default recipient.
  application_instance.template.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instance.template.service_provider_config.start_url
    string    Application startup URL.
  application_instance.template.template_id
    string    Unique ID of an application template.
  application_instance.template.template_version
    string    Application template version.
  application_instance.service_provider_config
    string    Service provider configuration.
  application_instance.service_provider_config.audience
    string    SAML audience.
  application_instance.service_provider_config.require_request_signature
    boolean    Whether a signature is required.
  application_instance.service_provider_config.consumers.[N].binding
    string    SAML transmission protocol.
  application_instance.service_provider_config.consumers.[N].default_value
    boolean    Whether the recipient is the default recipient.
  application_instance.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instance.service_provider_config.start_url
    string    Application startup URL.
  application_instance.client_id
    string    OIDC Client ID
  application_instance.end_user_visible
    boolean    Visible to users or not.
  application_instance.managed_account
    string    Account ID of a group member.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "application_instance": {
    "active_certificate": {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate",
      "certificate_id": "cer-ea56cf20-4ec3-445a-883f-eb70f35fe7d1",
      "expiry_date": 1911427200000,
      "issue_date": 1753695145064,
      "key_size": "3072",
      "status": "ACTIVE"
    },
    "application_instance_id": "app-ins-a033c907016a59ae",
    "client_id": null,
    "display": {
      "description": "Custom SAML 2.0 application",
      "display_name": "Custom SAML 2.0 application",
      "icon": ""
    },
    "end_user_visible": null,
    "identity_provider_config": {
      "issuer_url": "https://idcenter.ulanqab.huawei.com/v1/saml/assertion/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "metadata_url": "https://idcenter.ulanqab.huawei.com/v1/saml/metadata/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "remote_login_url": "https://idcenter.ulanqab.huawei.com/v1/saml/assertion/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ==",
      "remote_logout_url": "https://idcenter.ulanqab.huawei.com/v1/saml/logout/OGMxZWVmM2EyNDE5NDVmNjljM2QzYTZiMDI1MmU3ODNfZC05NDE0MDdiNGIzX2FwcC1pbnMtYTAzM2M5MDcwMTZhNTlhZQ=="
    },
    "managed_account": "8c1eef3a241945f69c3d3a6b0252e783",
    "name": "a689ebed-1b68-44b0-af97-0be880c30127",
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
      "ttl": "P5Y"
    },
    "service_provider_config": {
      "audience": null,
      "consumers": null,
      "require_request_signature": false,
      "start_url": null
    },
    "status": "CREATED",
    "template": {
      "application": {
        "application_id": "app-ff1258a63a4axxxx",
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
    },
    "visible": true
  }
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
