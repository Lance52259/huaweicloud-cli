# UpdateDomainNew

Modifies a domain controller.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/domains`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    required    string    body    Domain type.
    **KERBEROS**: interconnection with AD
    **OPEN_API**: interconnection with the UOS domain controller in OPEN_API mode
  --ad_domain_info.active_dns_ip
    optional    string    body    Primary DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domain_info.active_domain_ip
    optional    string    body    Primary domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domain_info.active_domain_name
    optional    string    body    Primary domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domain_info.cba_enabled
    optional    boolean    body    Whether to enable smartcard authentication.
  --ad_domain_info.certificate_id
    optional    string    body    Smartcard certificate ID.
  --ad_domain_info.delete_computer_object
    optional    integer    body    Whether to delete the corresponding computer object from the AD when deleting the desktop. The value 0 indicates that the computer object is not deleted, and the value 1 indicates that the computer object is deleted.
  --ad_domain_info.domain_admin_account
    optional    string    body    Domain administrator account. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The account must be an existing domain administrator account on the Windows AD server.
  --ad_domain_info.domain_controllers.[N].dc_ip
    optional    string    body    IP address of the domain controller.
  --ad_domain_info.domain_controllers.[N].dc_name
    optional    string    body    Name of the domain controller.
  --ad_domain_info.domain_name
    optional    string    body    Domain name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The domain name must be an existing domain name on the Windows AD server and can contain a maximum of 55 characters.
  --ad_domain_info.domain_password
    optional    string    body    Domain administrator account and password. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domain_info.domain_type
    optional    string    body    Domain type.
    - LITE_AS: local authentication
    - LOCAL_AD: local AD
    When **domain_type** is set to **LOCAL_AD**, ensure that the selected VPC can be connected to the network to which the AD belongs.
  --ad_domain_info.id
    optional    string    body    Domain ID.
  --ad_domain_info.standby_dns_ip
    optional    string    body    Standby DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domain_info.standby_domain_ip
    optional    string    body    Backup domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domain_info.standby_domain_name
    optional    string    body    Backup domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domain_info.tls_config.cert_end_time
    optional    string    body    Time when the certificate expires, for example, 2022-01-25T09:24:27.
  --ad_domain_info.tls_config.cert_pem
    optional    string    body    PEM content. If the content exists, update it. Otherwise, upload it. The query result is not returned.
  --ad_domain_info.tls_config.cert_start_time
    optional    string    body    Time when the certificate starts to take effect, for example, 2022-01-25T09:24:27.
  --ad_domain_info.use_ldaps
    optional    boolean    body    Whether to enable LDAPS.
  --auth_config_id
    optional    string    body    Authentication configuration ID.
  --uos_domain_info.app_cert
    optional    string    body    Public key of the client certificate.
  --uos_domain_info.app_cert_id
    optional    string    body    Public key ID of the client certificate. This parameter is mandatory when the client certificate needs to be updated.
  --uos_domain_info.app_cert_key
    optional    string    body    Private key of the client certificate.
  --uos_domain_info.id
    optional    string    body    Domain controller ID.
  --uos_domain_info.internal_service_address
    optional    string    body    Internal service address of the domain management system.
  --uos_domain_info.main_dc_address
    optional    string    body    Domain management platform address.
  --uos_domain_info.open_interface_address
    optional    string    body    Open interface address of the domain management system.
  --uos_domain_info.open_interface_domain_name
    optional    string    body    Domain name of the open interface of the domain management system.
  --uos_domain_info.openapi_ca_cert
    optional    string    body    Server CA.
  --uos_domain_info.openapi_ca_cert_id
    optional    string    body    Server CA ID. This parameter is mandatory when the server CA needs to be updated.
  --uos_domain_info.user_password
    optional    string    body    Password of the domain administrator.
  --uos_domain_info.username
    optional    string    body    Domain administrator.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateDomainNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateDomainNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ad_domain_info": {
      "active_dns_ip": "string",
      "active_domain_ip": "string",
      "active_domain_name": "string",
      "cba_enabled": true,
      "certificate_id": "string",
      "delete_computer_object": 0,
      "domain_admin_account": "string",
      "domain_controllers": [
        {
          "dc_ip": "string",
          "dc_name": "string"
        }
      ],
      "domain_name": "string",
      "domain_password": "string",
      "domain_type": "LITE_AS",
      "id": "string",
      "standby_dns_ip": "string",
      "standby_domain_ip": "string",
      "standby_domain_name": "string",
      "tls_config": {
        "cert_end_time": "string",
        "cert_pem": "string",
        "cert_start_time": "string"
      },
      "use_ldaps": true
    },
    "auth_config_id": "string",
    "auth_type": "KERBEROS",
    "uos_domain_info": {
      "app_cert": "string",
      "app_cert_id": "c711a46xxxxxxx7cf6da8800",
      "app_cert_key": "string",
      "id": "c711a46xxxxxxx7cf6da8800",
      "internal_service_address": "https://127.0.0.1:4435",
      "main_dc_address": "https://127.0.0.1:4433",
      "open_interface_address": "https://127.0.0.1:4434",
      "open_interface_domain_name": "udcp-openapi.uniontech.com",
      "openapi_ca_cert": "string",
      "openapi_ca_cert_id": "c711a46xxxxxxx7cf6da8800",
      "user_password": "password",
      "username": "admin"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateDomainNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
