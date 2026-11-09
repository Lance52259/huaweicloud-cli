# ListApplicationInstances

This API is used to list application instances. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/application-instances`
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
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter ListApplicationInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListApplicationInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter ListApplicationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_instances.[N].active_certificate
    string    Activated certificates.
  application_instances.[N].active_certificate.algorithm
    string    Certificate generation algorithm.
  application_instances.[N].active_certificate.certificate
    string    Application certificate.
  application_instances.[N].active_certificate.certificate_id
    string    Application certificate ID.
  application_instances.[N].active_certificate.expiry_date
    integer    Certificate expiration time.
  application_instances.[N].active_certificate.status
    string    Certificate status.
  application_instances.[N].active_certificate.key_size
    string    Key size.
  application_instances.[N].active_certificate.issue_date
    integer    Certificate generation time.
  application_instances.[N].display
    string    Display information of an application.
  application_instances.[N].display.description
    string    Application description.
  application_instances.[N].display.display_name
    string    Application display name.
  application_instances.[N].display.icon
    string    Application icon.
  application_instances.[N].identity_provider_config
    string    Identity provider configuration.
  application_instances.[N].identity_provider_config.issuer_url
    string    Identity provider issuer.
  application_instances.[N].identity_provider_config.metadata_url
    string    Identity provider metadata.
  application_instances.[N].identity_provider_config.remote_login_url
    string    Remote login link of the identity provider.
  application_instances.[N].identity_provider_config.remote_logout_url
    string    Remote logout link of the identity provider
  application_instances.[N].application_instance_id
    string    Unique ID of an application instance.
  application_instances.[N].name
    string    Application UUID.
  application_instances.[N].visible
    boolean    Whether an application is visible on the user portal.
  application_instances.[N].response_config
    string    Application attribute configuration.
  application_instances.[N].response_config.properties.{*}.source.[N]
    array<string>    Attribute mapping value.
  application_instances.[N].response_config.subject
    string    Subject attribute mapping configuration.
  application_instances.[N].response_config.subject.source.[N]
    array<string>    Attribute mapping value.
  application_instances.[N].response_config.relay_state
    string    Relay state.
  application_instances.[N].response_config.ttl
    string    Session expiration time.
  application_instances.[N].response_schema_config
    string    Configuration for application schema attribute mapping.
  application_instances.[N].response_schema_config.properties.{*}.attr_name_format
    string    Additional attribute format.
  application_instances.[N].response_schema_config.properties.{*}.include
    string    Included or not.
  application_instances.[N].response_schema_config.subject
    string    Schema configuration for subject attribute mapping.
  application_instances.[N].response_schema_config.subject.name_id_format
    string    NameID format.
  application_instances.[N].response_schema_config.subject.include
    string    Included or not.
  application_instances.[N].response_schema_config.supported_name_id_formats.[N]
    array<string>    Subject NameID format supported by an application.
  application_instances.[N].security_config
    string    Certificate configuration.
  application_instances.[N].security_config.ttl
    string    Certificate expiration time.
  application_instances.[N].status
    string    Application instance status.
  application_instances.[N].template
    string    Information about the template that an application depends on.
  application_instances.[N].template.application
    string    Display information of an application template.
  application_instances.[N].template.application.application_id
    string    Application ID. Its prefix is **app-**.
  application_instances.[N].template.application.display
    string    Display information of an application.
  application_instances.[N].template.application.display.description
    string    Application description.
  application_instances.[N].template.application.display.display_name
    string    Application display name.
  application_instances.[N].template.application.display.icon
    string    Application icon.
  application_instances.[N].template.application.application_type
    string    Application type.
  application_instances.[N].template.response_config
    string    Application attribute configuration.
  application_instances.[N].template.response_config.properties.{*}.source.[N]
    array<string>    Attribute mapping value.
  application_instances.[N].template.response_config.subject
    string    Subject attribute mapping configuration.
  application_instances.[N].template.response_config.subject.source.[N]
    array<string>    Attribute mapping value.
  application_instances.[N].template.response_config.relay_state
    string    Relay state.
  application_instances.[N].template.response_config.ttl
    string    Session expiration time.
  application_instances.[N].template.response_schema_config
    string    Mapping configuration of application attributes.
  application_instances.[N].template.response_schema_config.properties.{*}.attr_name_format
    string    Additional attribute format.
  application_instances.[N].template.response_schema_config.properties.{*}.include
    string    Included or not.
  application_instances.[N].template.response_schema_config.subject
    string    Schema configuration for subject attribute mapping.
  application_instances.[N].template.response_schema_config.subject.name_id_format
    string    NameID format.
  application_instances.[N].template.response_schema_config.subject.include
    string    Included or not.
  application_instances.[N].template.response_schema_config.supported_name_id_formats.[N]
    array<string>    Subject NameID format supported by an application.
  application_instances.[N].template.sso_protocol
    string    Supported protocols.
  application_instances.[N].template.security_config
    string    Certificate configuration.
  application_instances.[N].template.security_config.ttl
    string    Certificate expiration time.
  application_instances.[N].template.service_provider_config
    string    Service provider configuration.
  application_instances.[N].template.service_provider_config.audience
    string    SAML audience.
  application_instances.[N].template.service_provider_config.require_request_signature
    boolean    Whether a signature is required.
  application_instances.[N].template.service_provider_config.consumers.[N].binding
    string    SAML transmission protocol.
  application_instances.[N].template.service_provider_config.consumers.[N].default_value
    boolean    Whether the recipient is the default recipient.
  application_instances.[N].template.service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instances.[N].template.service_provider_config.start_url
    string    Application startup URL.
  application_instances.[N].template.template_id
    string    Unique ID of an application template.
  application_instances.[N].template.template_version
    string    Application template version.
  application_instances.[N].service_provider_config
    string    Service provider configuration.
  application_instances.[N].service_provider_config.audience
    string    SAML audience.
  application_instances.[N].service_provider_config.require_request_signature
    boolean    Whether a signature is required.
  application_instances.[N].service_provider_config.consumers.[N].binding
    string    SAML transmission protocol.
  application_instances.[N].service_provider_config.consumers.[N].default_value
    boolean    Whether the recipient is the default recipient.
  application_instances.[N].service_provider_config.consumers.[N].location
    string    SAML ACS Url
  application_instances.[N].service_provider_config.start_url
    string    Application startup URL.
  application_instances.[N].client_id
    string    OIDC Client ID
  application_instances.[N].end_user_visible
    boolean    Visible to users or not.
  application_instances.[N].managed_account
    string    Account ID of a group member.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_instances": [
    {
      "active_certificate": {
        "algorithm": "SHA256withRSA",
        "certificate": "-----BEGIN CERTIFICATE-----\r\nMIIEzDCC***********r7b7bwtA7lyC5wVnaI5uU=\r\n-----END CERTIFICATE-----",
        "certificate_id": "cer-94b6ee1***********0d5cc7f",
        "expiry_date": 1913587200000,
        "issue_date": 1755825219580,
        "key_size": "3072",
        "status": "ACTIVE"
      },
      "application_instance_id": "app-ins-1e2dd44230b3195b",
      "client_id": null,
      "display": {
        "description": "***********",
        "display_name": "HuaweiCloud IAM",
        "icon": ""
      },
      "end_user_visible": null,
      "identity_provider_config": {
        "issuer_url": "https://idcenter.huaweicloud.com/v1/saml/assertion/OWVjNmY0ZjVkZDI4NDg1***********WUyZGQ0NDIzMGIzMTk1Yg==",
        "metadata_url": "https://idcenter.huaweicloud.com/v1/saml/metadata/OWVjNmY0ZjVkZDI4ND***********ZGQ0NDIzMGIzMTk1Yg==",
        "remote_login_url": "https://idcenter.huaweicloud.com/v1/saml/assertion/OWVjNmY0Zj***********GQ0NDIzMGIzMTk1Yg==",
        "remote_logout_url": "https://idcenter.huaweicloud.com/v1/saml/logout/OWVjNmY0ZjVkZDI4N***********UyZGQ0NDIzMGIzMTk1Yg=="
      },
      "managed_account": "9ec6f4f5dd***********c5428331",
      "name": "439977c1-8b******dca7cfc668bc",
      "response_config": {
        "properties": {
          "IAM_SAML_Attributes_domain_id": {
            "source": [
              "9ec********8331"
            ]
          },
          "IAM_SAML_Attributes_idp_id": {
            "source": [
              "IdCCCE"
            ]
          },
          "IAM_SAML_Attributes_redirect_url": {
            "source": [
              "https://console.huaweicloud.com/iam/?agencyId=********region=cn-north-4\u0026locale=zh-cn#/iam/users"
            ]
          },
          "UserName": {
            "source": [
              "${user:name}"
            ]
          }
        },
        "relay_state": null,
        "subject": {
          "source": [
            "${user:name}"
          ]
        },
        "ttl": "PT1H"
      },
      "response_schema_config": {
        "properties": {
          "IAM_SAML_Attributes_domain_id": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "IAM_SAML_Attributes_idp_id": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "IAM_SAML_Attributes_redirect_url": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          },
          "UserName": {
            "attr_name_format": "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
            "include": "YES"
          }
        },
        "subject": {
          "include": "REQUIRED",
          "name_id_format": "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
        },
        "supported_name_id_formats": []
      },
      "security_config": {
        "ttl": "P5Y"
      },
      "service_provider_config": {
        "audience": "https://auth.huaweicloud.com/",
        "consumers": [
          {
            "binding": "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST",
            "default_value": true,
            "location": "https://auth.huaweicloud.com/authui/saml/SAMLAssertionConsumer"
          }
        ],
        "require_request_signature": true,
        "start_url": null
      },
      "status": "ENABLED",
      "template": {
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
      },
      "visible": true
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
