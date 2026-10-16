# ShowDomainsNew

Queries domain controller configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/domains`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    optional    string    query    Authentication type.  - **OPEN_API**: UOS domain controller
```

## Examples

```bash
hcloud Workspace ShowDomainsNew --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uos_domain_list.[N].auth_config_id
    string    Authentication configuration ID.
  uos_domain_list.[N].id
    string    Domain controller ID.
  uos_domain_list.[N].type
    string    Domain type.
    **KERBEROS**: interconnection with AD
    **OPEN_API**: interconnection with the UOS domain controller in OPEN_API mode
  uos_domain_list.[N].domain_name
    string    UOS domain controller name.
  uos_domain_list.[N].username
    string    Domain administrator.
  uos_domain_list.[N].main_dc_address
    string    Domain management platform address.
  uos_domain_list.[N].open_interface_address
    string    Address of the open interface of the domain management system.
  uos_domain_list.[N].open_interface_domain_name
    string    Domain name of the open interface of the domain management system.
  uos_domain_list.[N].internal_service_address
    string    Internal service address of the domain management system.
  uos_domain_list.[N].app_cert_id
    string    Public key ID of the client certificate.
  uos_domain_list.[N].app_cert_start_time
    string    Start time of the validity period of the client certificate's public key.
  uos_domain_list.[N].app_cert_end_time
    string    End time of the validity period of the client certificate's public key.
  uos_domain_list.[N].openapi_ca_cert_id
    string    Server CA ID.
  uos_domain_list.[N].openapi_ca_cert_start_time
    string    Start time of the validity period of the server CA.
  uos_domain_list.[N].openapi_ca_cert_end_time
    string    End time of the validity period of the server CA.
  domain_infos.[N].id
    string    Domain ID.
  domain_infos.[N].domain_type
    string    Domain type.
    - LITE_AS: local authentication
    - LOCAL_AD: local AD
    When **domain_type** is set to **LOCAL_AD**, ensure that the selected VPC can be connected to the network to which the AD belongs.
  domain_infos.[N].domain_name
    string    Domain name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The domain name must be an existing domain name on the Windows AD server and can contain a maximum of 55 characters.
  domain_infos.[N].domain_admin_account
    string    Domain administrator account. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The account must be an existing domain administrator account on the Windows AD server.
  domain_infos.[N].domain_password
    string    Domain administrator account and password. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  domain_infos.[N].active_domain_ip
    string    Primary domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  domain_infos.[N].active_domain_name
    string    Primary domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  domain_infos.[N].standby_domain_ip
    string    Backup domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  domain_infos.[N].standby_domain_name
    string    Backup domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  domain_infos.[N].active_dns_ip
    string    Primary DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  domain_infos.[N].standby_dns_ip
    string    Standby DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  domain_infos.[N].delete_computer_object
    integer    Whether to delete the corresponding computer object from the AD when deleting the desktop. The value 0 indicates that the computer object is not deleted, and the value 1 indicates that the computer object is deleted.
  domain_infos.[N].use_ldaps
    boolean    Whether to enable LDAPS.
  domain_infos.[N].tls_config.cert_pem
    string    PEM content. If the content exists, update it. Otherwise, upload it. The query result is not returned.
  domain_infos.[N].tls_config.cert_start_time
    string    Time when the certificate starts to take effect, for example, 2022-01-25T09:24:27.
  domain_infos.[N].tls_config.cert_end_time
    string    Time when the certificate expires, for example, 2022-01-25T09:24:27.
  domain_infos.[N].cba_enabled
    boolean    Whether to enable smartcard authentication.
  domain_infos.[N].certificate_id
    string    Smartcard certificate ID.
  domain_infos.[N].domain_controllers.[N].dc_ip
    string    IP address of the domain controller.
  domain_infos.[N].domain_controllers.[N].dc_name
    string    Name of the domain controller.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "uos_domain_list": [
    {
      "app_cert_end_time": "2012-12-03T10:15:30",
      "app_cert_id": "c711a46xxxxxxx7cf6da8800",
      "app_cert_start_time": "2011-12-03T10:15:30",
      "auth_config_id": "string",
      "domain_name": "UOS",
      "id": "c711a46xxxxxxx7cf6da8800",
      "internal_service_address": "https://127.0.0.1:4435",
      "main_dc_address": "https://127.0.0.1:4433",
      "open_interface_address": "https://127.0.0.1:4434",
      "open_interface_domain_name": "udcp-openapi.uniontech.com",
      "openapi_ca_cert_end_time": "2012-12-03T10:15:30",
      "openapi_ca_cert_id": "c711a46xxxxxxx7cf6da8800",
      "openapi_ca_cert_start_time": "2011-12-03T10:15:30",
      "type": "OPEN_API",
      "username": "admin"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
