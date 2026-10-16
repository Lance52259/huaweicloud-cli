# ListWorkspaces

Queries Huawei Cloud Workspace details.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListWorkspaces --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID.
  is_global
    boolean    Whether the enabled service is a global service.
  ad_domains.domain_type
    string    Domain type.
    - LITE_AS: local authentication
    - LOCAL_AD: local AD
  ad_domains.domain_name
    string    Domain name. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.domain_admin_account
    string    Domain administrator account. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.active_domain_name
    string    Name of the primary domain controller. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.active_domain_ip
    string    IP address of the primary domain controller. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.standby_domain_name
    string    Name of the backup domain controller. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.standby_domain_ip
    string    IP address of the backup domain controller. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.active_dns_ip
    string    IP address of the primary DNS server. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.standby_dns_ip
    string    IP address of the standby DNS server. This parameter is valid when **domain_type** is set to **LOCAL_AD**.
  ad_domains.delete_computer_object
    string    Whether to delete the corresponding computer object from the AD when deleting the desktop. The value 0 indicates that the computer object is not deleted, and the value 1 indicates that the computer object is deleted.
  ad_domains.use_ldaps
    boolean    Whether to enable LDAPS.
  ad_domains.tls_config.cert_pem
    string    PEM content. If the content exists, update it. Otherwise, upload it. The query result is not returned.
  ad_domains.tls_config.cert_start_time
    string    Time when the certificate starts to take effect, for example, 2022-01-25T09:24:27.
  ad_domains.tls_config.cert_end_time
    string    Time when the certificate expires, for example, 2022-01-25T09:24:27.
  ad_domains.cba_enabled
    boolean    Whether to enable smartcard authentication.
  ad_domains.certificate_id
    string    Smartcard certificate ID.
  ad_domains.domain_controllers.[N].dc_ip
    string    IP address of the domain controller.
  ad_domains.domain_controllers.[N].dc_name
    string    Name of the domain controller.
  vpc_id
    string    VPC ID.
  vpc_name
    string    VPC name.
  access_mode
    string    Access mode.
    - INTERNET: access through Internet
    - DEDICATED: access through Direct Connect
    - DEDICATED: access through Internet or Direct Connect
  adn_conflict_network
    string    Conflicted CIDR blocks in ADN network access. Multiple CIDR blocks are separated by semicolons (;). A maximum of 50 CIDR blocks are allowed.
  dedicated_subnets
    string    Direct Connect access CIDR. This parameter is returned only when **access_mode** is set to **DEDICATED** or **BOTH**.
  dedicated_access_address
    string    Direct Connect access address. This parameter is returned only when **access_mode** is set to **DEDICATED** or **BOTH**.
  internet_access_address
    string    Internet access address. This parameter is returned only when **access_mode** is set to **INTERNET** or **BOTH**.
  internet_access_port
    string    Internet access port.
  status
    string    Huawei Cloud Workspace service status.
    - PREPARING: The service is ready for subscription.
    - SUBSCRIBING: The service is being subscribed.
    - SUBSCRIBED: The service has been subscribed.
    - SUBSCRIPTION_FAILED: The service cannot be subscribed.
    - DEREGISTERING: The service is being unsubscribed.
    - DEREGISTRATION_FAILED: The service cannot be unsubscribed.
    - CLOSED: The service has been unsubscribed and is not subscribed.
  access_status
    string    Status of the task for switching between the Internet and Direct Connect.
    - init: initial status after the service is enabled.
    - available: The task has been successfully executed and is restored to the normal state.
    - internetOpening: Internet access is being enabled.
    - dedicatedOpening: indicates that Direct Connect is being enabled.
    - internetOpenFailed: Failed to enable Internet access.
    - dedicatedOpenFailed: Failed to enable Direct Connect.
    - openSuccess: The access mode is successfully enabled.
    - internetClosing: Internet access is being disabled.
    - dedicatedClosing: The private line is being disabled.
    - internetCloseFailed: Failed to disable the Internet access mode.
    - dedicatedCloseFailed: Failed to disable the private line access mode.
    - closeSuccess: The access mode is successfully disabled.
    - internetAccessPortModifying: The Internet access port is being changed.
    - internetAccessPortModifyFailed: The port fails to be changed.
  subnet_ids.[N].subnet_id
    string    Subnet network ID.
  vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    Information about used subnets.
  vpc_config_infos.[N].vpc_id
    string    VPC ID.
  vpc_config_infos.[N].subnet_ids.[N]
    array<string>    Subnet IDs
  vpc_config_infos.[N].default_access_vpc
    boolean    Whether the default access VPC is used.
  management_subnet_cidr
    string    Subnet CIDR of the management component.
  infrastructure_security_group.id
    string    Security group ID.
  infrastructure_security_group.name
    string    Security group name.
  desktop_security_group.id
    string    Security group ID.
  desktop_security_group.name
    string    Security group name.
  closable
    boolean    Whether the service can be unsubscribed.
  config_status
    string    Configuration status.
    - 0: The service has been subscribed and connected to the AD.
    - 1: The service has been subscribed but the AD configuration failed.
    - 2: The service has been subscribed but other errors occurred after the AD configuration failed.
    - 3: The service has been subscribed but the AD is not connected.
  progress
    string    Progress of subscribing to or unsubscribing from the service. The value is a percentage, for example, 100%.
  job_id
    string    ID of the task for subscribing to or unsubscribing from the service.
  fail_code
    integer    Error code.
  fail_reason
    string    Failure cause.
  enterprise_id
    string    Enterprise ID.
  enterprise_project_id
    string    Enterprise project ID.
  is_send_email
    boolean    Whether to send a notification email upon desktop unsubscription.
  authorized_collect_log
    boolean    Indicates whether to authorize log collection.
  authorized_hda_upgrade
    boolean    Indicates whether to authorize the hda upgrade.
  site_configs.[N].site_id
    string    Site ID.
  site_configs.[N].site_type
    string    Configuration status. - **CENTER**: center initialization - **IES**: edge initialization
  site_configs.[N].site_name
    string    Site name.
  site_configs.[N].status
    string    Huawei Cloud Workspace service status. - PREPARING: The service is ready for subscription. - SUBSCRIBING: The service is being subscribed. - SUBSCRIBED: The service has been subscribed. - SUBSCRIPTION_FAILED: The service cannot be subscribed. - DEREGISTERING: The service is being unsubscribed. - DEREGISTRATION_FAILED: The service cannot be unsubscribed. - CLOSED: The service has been unsubscribed and is not subscribed.
  site_configs.[N].access_status
    string    Status of the task for switching between the Internet and Direct Connect. - init: initial status after the service is enabled. - available: The task has been successfully executed and is restored to the normal state. - internetOpening: Internet access is being enabled. - dedicatedOpening: indicates that Direct Connect is being enabled. - internetOpenFailed: Failed to enable Internet access. - dedicatedOpenFailed: Failed to enable Direct Connect. - openSuccess: The access mode is successfully enabled. - internetClosing: Internet access is being disabled. - dedicatedClosing: The private line is being disabled. - internetCloseFailed: Failed to disable the Internet access mode. - dedicatedCloseFailed: Failed to disable the private line access mode. - closeSuccess: The access mode is successfully disabled. - internetAccessPortModifying: The Internet access port is being changed. - internetAccessPortModifyFailed: The port fails to be changed.
  site_configs.[N].config_status
    string    Configuration status. - 0: The service has been subscribed and connected to the AD. - 1: The service has been subscribed but the AD configuration failed. - 2: The service has been subscribed but other errors occurred after the AD configuration failed. - 3: The service has been subscribed but the AD is not connected.
  site_configs.[N].infrastructure_security_group.id
    string    Security group ID.
  site_configs.[N].infrastructure_security_group.name
    string    Security group name.
  site_configs.[N].desktop_security_group.id
    string    Security group ID.
  site_configs.[N].desktop_security_group.name
    string    Security group name.
  site_configs.[N].availability_zones.[N]
    array<string>    AZ used for subscribing to service resources.
  site_configs.[N].job_id
    string    ID of the task for subscribing to or unsubscribing from the service.
  site_configs.[N].progress
    string    The progress of initializing services or cleaning up resources, formatted as 100%.
  site_configs.[N].fail_code
    integer    Error code.
  site_configs.[N].fail_reason
    string    Failure cause.
  site_configs.[N].network_config.vpc_id
    string    VPC ID.
  site_configs.[N].network_config.vpc_name
    string    VPC name.
  site_configs.[N].network_config.subnet_ids.[N]
    array<string>    Service subnet. You can specify the returned network ID to subscribe to a desktop.
  site_configs.[N].network_config.management_subnet_cidr
    string    The subnet segment occupied by the backend management component.
  site_configs.[N].network_config.management_node_subnet_id
    string    The subnet ID occupied by the managed node among the business subnets returned by subnet_ids.
  site_configs.[N].network_config.vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    Information about used subnets.
  site_configs.[N].network_config.vpc_config_infos.[N].vpc_id
    string    VPC ID.
  site_configs.[N].network_config.vpc_config_infos.[N].subnet_ids.[N]
    array<string>    Subnet IDs
  site_configs.[N].network_config.vpc_config_infos.[N].default_access_vpc
    boolean    Whether the default access VPC is used.
  site_configs.[N].network_config.dc_vnc_ip
    string    User-defined Direct Connect VNC address.
  site_configs.[N].access_config.access_mode
    string    Access mode. - INTERNET: access through Internet - DEDICATED: access through Direct Connect - BOTH: access through Internet or Direct Connect
  site_configs.[N].access_config.internet_access_address
    string    Internet access address. This parameter is returned only when **access_mode** is set to **INTERNET** or **BOTH**.
  site_configs.[N].access_config.internet_access_port
    string    Internet access port.
  site_configs.[N].access_config.dedicated_access_address
    string    Direct Connect access address. This parameter is returned only when **access_mode** is set to **DEDICATED** or **BOTH**.
  site_configs.[N].access_config.dedicated_access_standby_address.[N]
    array<string>    Dedicated line access backup address, this parameter will only be returned when the dedicated line backup route is activated.
  site_configs.[N].access_config.standby_address_result_code
    string    Dedicated Line Backup Line Failure Error Code.
  site_configs.[N].access_config.dedicated_cidrs
    string    Dedicated Line Access Network Segment. The access mode includes the dedicated line method as an optional selection. Multiple network segment information should be separated by semicolons, and the list length should not exceed 5.
  site_configs.[N].closable
    boolean    Whether the service can be unsubscribed.
  dc_vnc_ip
    string    User-defined Direct Connect VNC address.
  is_authorized_install_agent
    boolean    Whether to grant the permission for automatic agent plug-in installation on desktops.
  is_support_ipv6
    boolean    Whether IPv6 is supported.
  enable_user_create_snapshot
    boolean    Whether to authorize end tenants to create snapshots.
  complete_time
    string    Time when the registration is completed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_mode": "BOTH",
  "access_status": "openSuccess",
  "ad_domains": {
    "active_dns_ip": "192.168.0.131",
    "active_domain_ip": "192.168.0.131",
    "active_domain_name": "ecs-ad.vdesktop.com",
    "cba_enabled": true,
    "certificate_id": "xxxxxxxxxxx",
    "domain_admin_account": "vdsadmin",
    "domain_name": "vdesktop.com",
    "domain_type": "LOCAL_AD",
    "standby_dns_ip": "",
    "standby_domain_ip": "",
    "standby_domain_name": ""
  },
  "authorized_collect_log": false,
  "authorized_hda_upgrade": false,
  "closable": false,
  "config_status": "0",
  "dedicated_access_address": "https://192.168.0.53",
  "dedicated_subnets": "192.168.0.0/24;10.0.0.0/16",
  "desktop_security_group": {
    "id": "04abbdf6-e848-4c90-bdb1-6de856fa8a34",
    "name": "WorkspaceUserSecurityGroup"
  },
  "id": "8aa1908f74824d8701748bf039600065",
  "infrastructure_security_group": {
    "id": "ffba6eda-5170-4343-b8a3-c306e0f21c88",
    "name": "WorkspaceManagerSecurityGroup"
  },
  "internet_access_address": "https://172.16.25.134",
  "internet_access_port": "443",
  "is_send_email": true,
  "management_subnet_cidr": "192.168.0.0/24",
  "progress": "100%",
  "status": "SUBSCRIBED",
  "subnet_ids": [
    {
      "subnet_id": "5dee0216-2260-47c2-9368-98a27d910e55"
    }
  ],
  "vpc_config_infos": [
    {
      "default_access_vpc": true,
      "subnet_ids": [
        "04abbdf6-e848-4c90-bdb1-6de85subnet1"
      ],
      "vpc_id": "04abbdf6-e848-4c90-bdb1-6de856favpc1"
    },
    {
      "subnet_ids": [
        "04abbdf6-e848-4c90-bdb1-6de85subnet3"
      ],
      "vpc_id": "04abbdf6-e848-4c90-bdb1-6de856favpc2"
    }
  ],
  "vpc_id": "fd3b4069-ac1e-45d2-ba27-4c18cd692d26",
  "vpc_name": "vpc-be75"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
