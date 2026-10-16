# ListWorkspaces

该接口用于查询云办公服务详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ListWorkspaces --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识ID。
  is_global
    boolean    开通服务是否是全局服务。
  ad_domains.domain_type
    string    域类型。
    - LITE_AS：本地认证。
    - LOCAL_AD：本地AD。
  ad_domains.domain_name
    string    域名，域类型为LOCAL_AD时有值。
  ad_domains.domain_admin_account
    string    域管理员账号，域类型为LOCAL_AD时有值。
  ad_domains.active_domain_name
    string    主域控制器名称，域类型为LOCAL_AD时有值。
  ad_domains.active_domain_ip
    string    主域控制器IP地址，域类型为LOCAL_AD时有值。
  ad_domains.standby_domain_name
    string    备域控制器名称，域类型为LOCAL_AD时有值。
  ad_domains.standby_domain_ip
    string    备域控制器IP地址，域类型为LOCAL_AD时有值。
  ad_domains.active_dns_ip
    string    主DNS IP地址，域类型为LOCAL_AD时有值。
  ad_domains.standby_dns_ip
    string    备DNS IP地址，域类型为LOCAL_AD时有值。
  ad_domains.delete_computer_object
    string    是否在删除桌面的同时删除AD上对应的计算机对象，'0'代表不删除，'1'代表删除。
  ad_domains.use_ldaps
    boolean    是否开启LDAPS。
  ad_domains.tls_config.cert_pem
    string    pem内容, 有则更新，无则上传。查询不返回。
  ad_domains.tls_config.cert_start_time
    string    证书生效开始时间，时间参考样例 2022-01-25T09:24:27。
  ad_domains.tls_config.cert_end_time
    string    证书生效截止时间，时间参考样例 2022-01-25T09:24:27。
  ad_domains.cba_enabled
    boolean    是否开启智能卡认证。
  ad_domains.certificate_id
    string    智能卡证书id。
  ad_domains.domain_controllers.[N].dc_ip
    string    域控制器IP地址。
  ad_domains.domain_controllers.[N].dc_name
    string    域控制器名称。
  vpc_id
    string    VPC ID。
  vpc_name
    string    VPC名称。
  access_mode
    string    接入方式。
    - INTERNET：表示互联网接入。
    - DEDICATED：表示专线接入。
    - BOTH：表示同时支持互联网接入和专线接入。
  adn_conflict_network
    string    ADN上网冲突网段列表，多个网段信息用分号隔开，列表长度不超过50。
  dedicated_subnets
    string    专线接入网段，只有access_mode为“DEDICATED”或“BOTH”时才会返回该参数。
  dedicated_access_address
    string    专线接入地址，只有access_mode为“DEDICATED”或“BOTH”时才会返回该参数。
  internet_access_address
    string    互联网接入地址，只有access_mode为“INTERNET”或“BOTH”时才会返回该参数。
  internet_access_port
    string    互联网接入端口。
  status
    string    云办公服务的状态。
    - PREPARING：准备开通。
    - SUBSCRIBING：开通中。
    - SUBSCRIBED：已开通。
    - SUBSCRIPTION_FAILED：开通失败。
    - DEREGISTERING：销户中。
    - DEREGISTRATION_FAILED：销户失败。
    - RECYCLING：清理资源中。
    - RECYCLED：清理资源成功。
    - RECYCLE_FAILED：清理资源失败。
    - CLOSED：已销户未开通。
  access_status
    string    互联网和专线切换任务的状态。
    - init： 初始化 - 开通服务后的初始状态。
    - available： 可用 - 执行过任务且成功后恢复的正常状态。
    - internetOpening： 开启中 - 开通互联网接入开启中。
    - dedicatedOpening： 开启中 - 开通专线接入开启中。
    - internetOpenFailed： 开启失败 - 开通互联网接入开启失败。
    - dedicatedOpenFailed： 开启失败 - 开通专线接入开启失败。
    - openSuccess： 开启成功 - 开通接入方式成功。
    - internetClosing： 关闭中 - 关闭互联网接入关闭中。
    - dedicatedClosing： 关闭中 - 关闭专线接入关闭中。
    - internetCloseFailed： 关闭失败 - 关闭互联网接入方式失败。
    - dedicatedCloseFailed： 关闭失败 - 关闭专线接入方式失败。
    - closeSuccess： 关闭成功 - 关闭接入方式成功。
    - internetAccessPortModifying： 互联网接入端口修改中。
    - internetAccessPortModifyFailed： 端口修改失败。
  subnet_ids.[N].subnet_id
    string    子网的网络ID。
  vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    已使用的子网信息。
  vpc_config_infos.[N].vpc_id
    string    VPC ID。
  vpc_config_infos.[N].subnet_ids.[N]
    array<string>    子网ID列表。
  vpc_config_infos.[N].default_access_vpc
    boolean    是否为默认接入VPC。
  management_subnet_cidr
    string    管理组件的子网网段。
  infrastructure_security_group.id
    string    安全组ID。
  infrastructure_security_group.name
    string    安全组名称。
  desktop_security_group.id
    string    安全组ID。
  desktop_security_group.name
    string    安全组名称。
  closable
    boolean    是否可以取消服务。
  config_status
    string    配置状态。
    - "0"： 开通服务成功，且对接AD成功。
    - "1"： 开通服务成功，但AD配置失败。
    - "2"： 开通服务成功，但AD配置失败后存在其他错误。
    - "3"： 开通服务成功，AD未开启对接。
  progress
    string    开通服务或注销服务的进度，格式为百分比，如：100%。
  job_id
    string    开通服务或取消服务的任务ID。
  fail_code
    integer    失败错误码。
  fail_reason
    string    失败原因。
  enterprise_id
    string    企业ID。
  enterprise_project_id
    string    企业项目ID。
  is_send_email
    boolean    桌面退订是否发送邮件通知。
  authorized_collect_log
    boolean    是否授权收集日志。
  authorized_hda_upgrade
    boolean    是否授权hda升级。
  site_configs.[N].site_id
    string    站点id。
  site_configs.[N].site_type
    string    配置状态。
    - CENTER： 中心初始化
    - IES： 边缘初始化
  site_configs.[N].site_name
    string    站点名称。
  site_configs.[N].status
    string    云办公服务的状态。
    - PREPARING：准备初始化服务
    - SUBSCRIBING：初始化服务中
    - SUBSCRIBED：已初始化服务
    - SUBSCRIPTION_FAILED：初始化服务失败
    - DEREGISTERING：清理资源中
    - DEREGISTRATION_FAILED：清理资源失败
    - RECYCLING：清理资源中。
    - RECYCLED：清理资源成功。
    - RECYCLE_FAILED：清理资源失败。
    - CLOSED：已销户未初始化服务
  site_configs.[N].access_status
    string    互联网和专线切换任务的状态。
    - init： 初始化 - 开通服务后的初始状态
    - available： 可用 - 执行过任务且成功后恢复的正常状态
    - internetOpening： 开启中 - 开通互联网接入开启中
    - dedicatedOpening： 开启中 - 开通专线接入开启中
    - internetOpenFailed： 开启失败 - 开通互联网接入开启失败
    - dedicatedOpenFailed： 开启失败 - 开通专线接入开启失败
    - openSuccess： 开启成功 - 开通互联网接入成功
    - internetClosing： 关闭中 - 关闭互联网接入关闭中
    - dedicatedClosing： 关闭中 - 关闭专线接入关闭中
    - internetCloseFailed： 关闭失败 - 关闭互联网接入方式失败
    - dedicatedCloseFailed： 关闭失败 - 关闭专线接入方式失败
    - closeSuccess： 关闭成功 - 关闭接入方式成功
    - internetAccessPortModifying： 互联网接入端口修改中
    - internetAccessPortModifyFailed: 端口修改失败
  site_configs.[N].config_status
    string    配置状态。
    - "0"： 开通服务成功，且对接AD成功
    - "1"： 开通服务成功，但AD配置失败
    - "2"： 开通服务成功，但AD配置失败后存在其他错误
    - "3"： 开通服务成功，AD未开启对接
  site_configs.[N].infrastructure_security_group.id
    string    安全组ID。
  site_configs.[N].infrastructure_security_group.name
    string    安全组名称。
  site_configs.[N].desktop_security_group.id
    string    安全组ID。
  site_configs.[N].desktop_security_group.name
    string    安全组名称。
  site_configs.[N].availability_zones.[N]
    array<string>    开通服务资源使用的可用分区。
  site_configs.[N].job_id
    string    开通服务或取消服务的任务ID。
  site_configs.[N].progress
    string    初始化服务或清理资源的进度，格式为100%。
  site_configs.[N].fail_code
    integer    失败错误码。
  site_configs.[N].fail_reason
    string    失败原因。
  site_configs.[N].network_config.vpc_id
    string    VPC ID。
  site_configs.[N].network_config.vpc_name
    string    VPC名称。
  site_configs.[N].network_config.subnet_ids.[N]
    array<string>    业务子网，可以指定返回的网络ID订购桌面。
  site_configs.[N].network_config.management_subnet_cidr
    string    后端管理组件占用的子网网段。
  site_configs.[N].network_config.management_node_subnet_id
    string    subnet_ids所返回的业务子网中,被管理节点所占用的子网id。
  site_configs.[N].network_config.vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    已使用的子网信息。
  site_configs.[N].network_config.vpc_config_infos.[N].vpc_id
    string    VPC ID。
  site_configs.[N].network_config.vpc_config_infos.[N].subnet_ids.[N]
    array<string>    子网ID列表。
  site_configs.[N].network_config.vpc_config_infos.[N].default_access_vpc
    boolean    是否为默认接入VPC。
  site_configs.[N].network_config.dc_vnc_ip
    string    自定义的专线VNC地址。
  site_configs.[N].access_config.access_mode
    string    接入方式。
    - INTERNET：表示互联网接入
    - DEDICATED：表示专线接入
    - BOTH：表示同时支持互联网接入和专线接入
  site_configs.[N].access_config.internet_access_address
    string    互联网接入地址，只有access_mode为“INTERNET”或“BOTH”时才会返回该参数。
  site_configs.[N].access_config.internet_access_port
    string    互联网接入端口。
  site_configs.[N].access_config.dedicated_access_address
    string    专线接入地址，只有access_mode为“DEDICATED”或“BOTH”时才会返回该参数。
  site_configs.[N].access_config.dedicated_access_standby_address.[N]
    array<string>    专线接入备用地址，只有当开启专线备用线路时才会返回该参数。
  site_configs.[N].access_config.standby_address_result_code
    string    专线备用线路失败错误码。
  site_configs.[N].access_config.dedicated_cidrs
    string    专线接入网段。接入模式包含专线方式时选填，多个网段信息用分号隔开，列表长度不超过5。
  site_configs.[N].closable
    boolean    是否可以取消服务。
  dc_vnc_ip
    string    自定义的专线VNC地址。
  is_authorized_install_agent
    boolean    是否授权桌面自动安装agent插件。
  is_support_ipv6
    boolean    是否支持ipv6。
  enable_user_create_snapshot
    boolean    是否授权最终租户创建快照。
  complete_time
    string    开户完成时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
