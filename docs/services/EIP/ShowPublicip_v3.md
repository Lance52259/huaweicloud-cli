# ShowPublicip

查询弹性公网IP详情

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/publicips/{{publicip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicip_id
    required    string    path    弹性公网IP的ID
  --fields
    optional    array<string>    query    显示，形式为"fields=id&fields=owner&..."
     支持字段：id/project_id/ip_version/type/public_ip_address/public_ipv6_address/network_type/status/description/created_at/updated_at/vnic/bandwidth/associate_instance_type/associate_instance_id/lock_status/billing_info/tags/enterprise_project_id/publicip_pool_name/allow_share_bandwidth_types/alias/publicip_pool_id/public_border_group
```

## 请求示例

1. 执行 `hcloud EIP ShowPublicip/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ShowPublicip/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

```bash
hcloud EIP ShowPublicip/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  publicip.id
    string    功能说明：弹性公网IP唯一标识
  publicip.project_id
    string    功能说明：项目ID
  publicip.ip_version
    integer    功能说明：IP版本信息
    取值范围：4表示公网IP地址为public_ip_address地址;6表示公网IP地址为public_ipv6_address地址"
  publicip.public_ip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  publicip.public_ipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  publicip.network_type
    string    废弃，功能由publicip_pool_name继承，默认不显示。功能说明：弹性公网IP的网络类型
  publicip.status
    string    功能说明：弹性公网IP的状态
     取值范围：冻结FREEZED，绑定失败BIND_ERROR，绑定中BINDING，释放中PENDING_DELETE， 创建中PENDING_CREATE，创建中NOTIFYING，释放中NOTIFY_DELETE，更新中PENDING_UPDATE， 未绑定DOWN ，绑定ACTIVE，绑定ELB，绑定VPN，失败ERROR。
  publicip.description
    string    功能说明：弹性公网IP描述信息
    约束：用户以自定义方式标识资源，系统不感知
  publicip.public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：publicip只能绑定该字段相同的资源
  publicip.created_at
    string    功能说明：资源创建UTC时间
    格式:yyyy-MM-ddTHH:mm:ssZ
  publicip.updated_at
    string    功能说明：资源更新UTC时间
    格式:yyyy-MM-ddTHH:mm:ssZ
  publicip.type
    string    功能说明：弹性公网IP类型
  publicip.vnic.private_ip_address
    string    功能说明：私网IP地址
  publicip.vnic.device_id
    string    功能说明：端口所属设备ID
    约束：不支持设置和更新,由系统自动维护
  publicip.vnic.device_owner
    string    功能说明：设备所属
    取值范围：合法设备所属,如network:dhcp、network:VIP_PORT、network:router_interface_distributed、network:router_centralized_snat
    约束：不支持设置和更新,由系统自动维护
  publicip.vnic.vpc_id
    string    功能说明：虚拟私有云ID
  publicip.vnic.port_id
    string    功能说明：端口ID
  publicip.vnic.port_profile
    string    功能说明：端口profile信息
  publicip.vnic.mac
    string    功能说明：端口MAC地址
    约束：由系统分配,不支持指定
  publicip.vnic.vtep
    string    功能说明：VTEP IP
  publicip.vnic.vni
    string    功能说明：VXLAN ID
  publicip.vnic.instance_id
    string    功能说明：端口所属实例ID,例如RDS实例ID
    约束：不支持设置和更新,由系统自动维护
  publicip.vnic.instance_type
    string    功能说明：端口所属实例类型,例如“RDS”
    约束：不支持设置和更新,由系统自动维护
  publicip.bandwidth.id
    string    带宽ID
  publicip.bandwidth.size
    integer    功能描述：带宽大小
    取值范围：默认5Mbit/s~2000Mbit/s
  publicip.bandwidth.share_type
    string    功能说明：带宽类型,标识是否是共享带宽
    取值范围：PER，WHOLE。
      PER：独享带宽
      WHOLE：共享带宽
    约束：其中IPv6暂不支持WHOLE类型带宽。
  publicip.bandwidth.charge_mode
    string    功能说明：按流量计费还是按带宽计费
    取值范围：
    bandwidth：按带宽计费
    traffic：按流量计费
    95peak_plus：按增强型95计费
  publicip.bandwidth.name
    string    功能说明：带宽名称
    取值范围：1-64个字符,支持数字、字母、中文、_(下划线)、-(中划线)、.(点)
  publicip.bandwidth.billing_info
    string    功能说明：账单信息。如果billinginfo不为空，说明是包周期的带宽
  publicip.enterprise_project_id
    string    功能说明：企业项目ID。最大长度36字节,带“-”连字符的UUID格式,或者是字符串“0”。创建弹性公网IP时,给弹性公网IP绑定企业项目ID。
  publicip.billing_info
    string    功能说明：公网IP的订单信息
    约束：包周期才会有订单信息，按需资源此字段为空
  publicip.lock_status
    string    功能说明：记录公网IP当前的冻结状态
    约束：metadata类型，标识欠费冻结、公安冻结
    取值范围：police，locked
  publicip.associate_instance_type
    string    功能说明：公网IP绑定的实例类型
    取值范围：PORT、NATGW、ELB、ELBV1、VPN、null
  publicip.associate_instance_id
    string    功能说明：公网IP绑定的实例ID
  publicip.publicip_pool_id
    string    功能说明：公网IP所属网络的ID。publicip_pool_name对应的网络ID
  publicip.publicip_pool_name
    string    功能说明：弹性公网IP的网络类型, 包括公共池类型，如5_bgp/5_sbgp...，和用户购买的专属池。
    专属池见publcip_pool相关接口
  publicip.alias
    string    功能说明：弹性公网IP名称
  publicip.profile.local_network_port
    string    公网IP附属的5_xxx网络（如5_bgp）中的port_id
  publicip.profile.standalone
    boolean    标识公网IP是否是和虚机一起创建的。true-独立创建；false-和虚机一起创建
  publicip.profile.notify_status
    string    云服务标识公网IP创建进度, EIP服务内部使用。
  publicip.profile.create_time
    string    公网IP创建时间
  publicip.profile.fake_network_type
    boolean    该字段仅仅用于表示eip的bgp类型是否是真实的静态sbgp * 1. 如果为true，则该eip可以切换bgp类型 * 2. 如果为false，则该eip不可以切换bgp类型
  publicip.profile.create_source
    string    标识IP是和哪类资源一起购买的
  publicip.profile.ecs_id
    string    标识和公网IP一起购买的ecs的id
  publicip.profile.lock_status
    string    公网IP加锁状态, eg:"POLICE,LOCKED"。POLICE-公安冻结；LOCKED-普通冻结；普通冻结细分状态：ARREAR-欠费；DELABLE-可删除；
  publicip.profile.freezed_status
    string    公网IP冻结状态。
  publicip.profile.bandwith_info.bandwidth_name
    string    - 功能说明：带宽名称
  publicip.profile.bandwith_info.bandwidth_number
    integer    - 功能说明：带宽大小
  publicip.profile.bandwith_info.bandwidth_type
    string    - 功能说明：带宽类型
  publicip.profile.bandwith_info.bandwidth_id
    string    - 功能说明：带宽id
  publicip.fake_network_type
    boolean    默认不显示。该字段仅仅用于表示eip的bgp类型是否是真实的静态sbgp * 1. 如果为true，则该eip可以切换bgp类型 * 2. 如果为false，则该eip不可以切换bgp类型
  publicip.tags.[N]
    array<string>    默认不显示。用户标签
  publicip.associate_instance_metadata
    string    默认不显示。记录实例的更上一层归属。例如associate_instance_type为PORT，此字段记录PORT的device_id和device_owner信息。仅有限场景记录。
  publicip.associate_mode
    string    默认不显示。开启支持直通模式后展示，表示直通模式的标识。
  publicip.allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该
              publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  publicip.cascade_delete_by_instance
    boolean    默认不显示。表示该eip是否支持与实例同步删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip": {
    "alias": null,
    "allow_share_bandwidth_types": [
      "share"
    ],
    "associate_instance_id": "78aa6d7f-7111-434e-9a93-0dc6fdacff63",
    "associate_instance_type": "NATGW",
    "bandwidth": {
      "billing_info": "xxxx:xxxx:xxxx:xxxx",
      "charge_mode": "bandwidth",
      "id": "80549ae1-cf7a-4f39-a45f-bdb8e194a1f4",
      "name": "bandwidth-bd25-test",
      "share_type": "WHOLE",
      "size": 7
    },
    "billing_info": "",
    "created_at": "2020-02-19T08:12:51Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "0490aeae-ab8f-4764-b012-45645e9c0aa9",
    "ip_version": 4,
    "lock_status": "",
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "public_border_group": "center",
    "public_ip_address": "xx.xx.xx.xx",
    "public_ipv6_address": null,
    "publicip_pool_id": null,
    "publicip_pool_name": "5_mobile",
    "request_id": "c4962d006b34af3c2343de7f88ef65e3",
    "status": "ACTIVE",
    "type": "EIP",
    "updated_at": "2020-06-04T03:12:16Z",
    "vnic": {
      "device_id": "78aa6d7f-7111-434e-9a93-0dc6fdacff63",
      "device_owner": "network:nat_gateway",
      "instance_id": "",
      "instance_type": "",
      "mac": "fa:16:3e:83:6b:0a",
      "port_id": "9315fe52-9711-4f86-8b52-3592689564b2",
      "port_profile": null,
      "private_ip_address": "xx.xx.xx.xx",
      "vni": null,
      "vpc_id": "a26c231a-cf6f-48d3-83db-1e261d0e235a",
      "vtep": null
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
