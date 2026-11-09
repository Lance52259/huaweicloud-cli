# UpdateWorkspace

Modifies attributes of Huawei Cloud Workspace. Only one attribute type can be modified in a single request.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_mode
    optional    string    body    Access mode.
    - INTERNET: access through Internet
    - DEDICATED: access through Direct Connect
    - BOTH: access through Internet or Direct Connect
  --ad_domains.active_dns_ip
    optional    string    body    Primary DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domains.active_domain_ip
    optional    string    body    Primary domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domains.active_domain_name
    optional    string    body    Primary domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domains.cba_enabled
    optional    boolean    body    Whether to enable smartcard authentication.
  --ad_domains.certificate_id
    optional    string    body    Smartcard certificate ID.
  --ad_domains.delete_computer_object
    optional    integer    body    Whether to delete the corresponding computer object from the AD when deleting the desktop. The value 0 indicates that the computer object is not deleted, and the value 1 indicates that the computer object is deleted.
  --ad_domains.domain_admin_account
    optional    string    body    Domain administrator account. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The account must be an existing domain administrator account on the Windows AD server.
  --ad_domains.domain_controllers.[N].dc_ip
    optional    string    body    IP address of the domain controller.
  --ad_domains.domain_controllers.[N].dc_name
    optional    string    body    Name of the domain controller.
  --ad_domains.domain_name
    optional    string    body    Domain name. This parameter is mandatory when domain type is set to **LOCAL_AD**.
    The domain name must be an existing domain name on the Windows AD server and can contain a maximum of 55 characters.
  --ad_domains.domain_password
    optional    string    body    Domain administrator account and password. This parameter is mandatory when domain type is set to **LOCAL_AD**.
  --ad_domains.domain_type
    optional    string    body    Domain type.
    - LITE_AS: local authentication
    - LOCAL_AD: local AD
    When **domain_type** is set to **LOCAL_AD**, ensure that the selected VPC can be connected to the network to which the AD belongs.
  --ad_domains.id
    optional    string    body    Domain ID.
  --ad_domains.standby_dns_ip
    optional    string    body    Standby DNS IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.standby_domain_ip
    optional    string    body    Backup domain controller IP address. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.standby_domain_name
    optional    string    body    Backup domain controller name. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.tls_config.cert_end_time
    optional    string    body    Time when the certificate expires, for example, 2022-01-25T09:24:27.
  --ad_domains.tls_config.cert_pem
    optional    string    body    PEM content. If the content exists, update it. Otherwise, upload it. The query result is not returned.
  --ad_domains.tls_config.cert_start_time
    optional    string    body    Time when the certificate starts to take effect, for example, 2022-01-25T09:24:27.
  --ad_domains.use_ldaps
    optional    boolean    body    Whether to enable LDAPS.
  --ad_info.cba_enabled
    optional    boolean    body    Whether to enable smartcard authentication.
  --ad_info.certificate_id
    optional    string    body    Smartcard certificate ID.
  --ad_info.domain_admin_account
    optional    string    body    Domain administrator account.
  --ad_info.domain_password
    optional    string    body    Domain administrator account and password.
  --ad_info.domain_type
    optional    string    body    Domain type.
    - LITE_AS: LiteAS
    - LOCAL_AD: local AD
    When **domain_type** is set to **LOCAL_AD**, ensure that the selected VPC can be connected to the network to which the **LOCAL_AD** belongs.
  --adn_conflict_network
    optional    string    body    Conflicted CIDR blocks in ADN network access. Multiple CIDR blocks are separated by semicolons (;). A maximum of 50 CIDR blocks are allowed.
  --apply_dedicated_standby_network_param.address
    optional    string    body    Standby address specified by the tenant for Direct Connect.
  --apply_dedicated_standby_network_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --apply_dedicated_standby_network_param.port
    optional    integer    body    Standby address port specified by the tenant for Direct Connect.
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --authorized_collect_log
    optional    boolean    body    Indicates whether to authorize log collection.
  --authorized_hda_upgrade
    optional    boolean    body    Indicates whether to authorize the hda upgrade.
  --dc_vnc_ip
    optional    string    body    Whether to enable the function of accessing VNC through Direct Connect. If the value is **default**, the function is automatically enabled. If the value is a user-defined **dc_vnc_ip**, the function is directly used. If the value is **close**, the function is disabled.
  --dedicated_subnets
    optional    string    body    List of Direct Connect access network segments. Multiple network segments are separated by semicolons (;). The list contains a maximum of five network segments.
  --enable_user_create_snapshot
    optional    boolean    body    Whether to authorize end tenants to create snapshots.
  --enterprise_id
    optional    string    body    Enterprise ID.
  --internet_access_port
    optional    string    body    Internet access port.
  --is_authorized_install_agent
    optional    boolean    body    Whether to grant the permission for automatic agent plug-in installation on desktops.
  --is_send_email
    optional    boolean    body    Whether to send a notification email upon desktop unsubscription.
  --subnet_ids.[N]
    optional    array<string>    body    Subnet network IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateWorkspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_mode": "INTERNET",
    "ad_domains": {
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
    "ad_info": {
      "cba_enabled": true,
      "certificate_id": "string",
      "domain_admin_account": "string",
      "domain_password": "string",
      "domain_type": "LITE_AS"
    },
    "adn_conflict_network": "7.88.123.0/24;8.99.0.0/16",
    "apply_dedicated_standby_network_param": {
      "address": "string",
      "availability_zone": [
        {}
      ],
      "port": 0
    },
    "apply_shared_vpc_dedicated_param": {
      "address": "string",
      "availability_zone": [
        {}
      ],
      "port": 0
    },
    "authorized_collect_log": true,
    "authorized_hda_upgrade": true,
    "dc_vnc_ip": "string",
    "dedicated_subnets": "192.168.0.0/24;10.0.0.0/16",
    "enable_user_create_snapshot": true,
    "enterprise_id": "string",
    "internet_access_port": "string",
    "is_authorized_install_agent": true,
    "is_send_email": true,
    "subnet_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for modifying the service attributes of Huawei Cloud Workspace.
  enterprise_id
    string    Enterprise ID.
  dc_vnc_ip
    string    IP address for accessing VNC through Direct Connect.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "0000000059071dbc01591661d3990019"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
