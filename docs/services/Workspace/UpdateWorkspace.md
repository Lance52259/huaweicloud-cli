# UpdateWorkspace

该接口目前支持修改云办公服务属性。单次请求仅支持修改一种属性类型。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_mode
    optional    string    body    接入模式。
    - INTERNET：互联网接入。
    - DEDICATED：专线接入。
    - BOTH：代表两种接入方式都支持。
  --ad_domains.active_dns_ip
    optional    string    body    主DNS IP地址。域类型为LOCAL_AD时需要配置。
  --ad_domains.active_domain_ip
    optional    string    body    主域控制器IP地址。域类型为LOCAL_AD时需要配置。
  --ad_domains.active_domain_name
    optional    string    body    主域控制器名称。域类型为LOCAL_AD时需要配置。
  --ad_domains.cba_enabled
    optional    boolean    body    是否开启智能卡认证。
  --ad_domains.certificate_id
    optional    string    body    智能卡证书id。
  --ad_domains.delete_computer_object
    optional    integer    body    是否在删除桌面的同时删除AD上对应的计算机对象，0代表不删除，1代表删除。
  --ad_domains.domain_admin_account
    optional    string    body    域管理员账号。域类型为LOCAL_AD时需要配置。
    必须为AD服务器上已经存在的域管理员账号。
  --ad_domains.domain_controllers.[N].dc_ip
    optional    string    body    域控制器IP地址。
  --ad_domains.domain_controllers.[N].dc_name
    optional    string    body    域控制器名称。
  --ad_domains.domain_name
    optional    string    body    域名称。域类型为LOCAL_AD时需要配置。
    域名必须为AD服务器上已经存在的域名，且长度不超过55。
  --ad_domains.domain_password
    optional    string    body    域管理员账号密码。域类型为LOCAL_AD时需要配置。
  --ad_domains.domain_type
    optional    string    body    域类型。
    - LITE_AS：本地认证。
    - LOCAL_AD：本地AD。
    说明：域类型为“LOCAL_AD”时，请确保所选VPC网络与AD所属网络可连通。
  --ad_domains.id
    optional    string    body    域id。
  --ad_domains.standby_dns_ip
    optional    string    body    备DNS IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domains.standby_domain_ip
    optional    string    body    备域控制器IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domains.standby_domain_name
    optional    string    body    备域控制器名称。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domains.tls_config.cert_end_time
    optional    string    body    证书生效截止时间，时间参考样例 2022-01-25T09:24:27。
  --ad_domains.tls_config.cert_pem
    optional    string    body    pem内容, 有则更新，无则上传。查询不返回。
  --ad_domains.tls_config.cert_start_time
    optional    string    body    证书生效开始时间，时间参考样例 2022-01-25T09:24:27。
  --ad_domains.use_ldaps
    optional    boolean    body    是否开启LDAPS。
  --ad_info.cba_enabled
    optional    boolean    body    是否开启智能卡认证。
  --ad_info.certificate_id
    optional    string    body    智能卡证书id。
  --ad_info.domain_admin_account
    optional    string    body    域管理员账号。
  --ad_info.domain_password
    optional    string    body    域管理员账号密码。
  --ad_info.domain_type
    optional    string    body    域类型。
    - LITE_AS：LiteAS。
    - LOCAL_AD：本地AD。
    说明：域类型为“LOCAL_AD”时，请确保所选VPC网络与“LOCAL_AD”所属网络可连通。
  --adn_conflict_network
    optional    string    body    ADN上网冲突网段列表，多个网段信息用分号隔开，列表长度不超过50。
  --apply_dedicated_standby_network_param.address
    optional    string    body    租户指定的专线备用地址。
  --apply_dedicated_standby_network_param.availability_zone.[N]
    optional    array<string>    body    开通服务资源使用的可用分区，默认随机使用2个可用区。
  --apply_dedicated_standby_network_param.port
    optional    integer    body    租户指定的专线备用地址端口。
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    租户指定的共享Vpc专线地址。
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    开通服务资源使用的可用分区，默认随机使用2个可用区。
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    租户指定共享Vpc专线地址端口。
  --authorized_collect_log
    optional    boolean    body    是否授权收集日志。
  --authorized_hda_upgrade
    optional    boolean    body    是否授权hda升级。
  --dc_vnc_ip
    optional    string    body    开通专线访问VNC功能，如果传入的是default则自动创建，如果传入的自定义的dc_vnc_ip则直接使用，如果传入的是close表示关闭自定义VNC。
  --dedicated_subnets
    optional    string    body    专线接入网段列表，多个网段信息用分号隔开，列表长度不超过5。
  --enable_user_create_snapshot
    optional    boolean    body    是否授权最终租户创建快照。
  --enterprise_id
    optional    string    body    企业ID。
  --internet_access_port
    optional    string    body    互联网接入端口。
  --is_authorized_install_agent
    optional    boolean    body    是否授权桌面自动安装agent插件。
  --is_send_email
    optional    boolean    body    桌面退订是否发送邮件通知。
  --subnet_ids.[N]
    optional    array<string>    body    子网的网络ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    修改云办公服务属性的任务ID。
  enterprise_id
    string    企业ID。
  dc_vnc_ip
    string    专线vnc访问的ip。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000059071dbc01591661d3990019"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
