# ListPublicips

查询弹性公网IP列表信息

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/publicips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alias
    optional    array<string>    query    根据alias过滤
  --alias_like
    optional    string    query    根据alias模糊搜索
  --allow_share_bandwidth_type_any
    optional    array<string>    query    共享带宽类型，根据任一共享带宽类型过滤EIP列表。
    可以指定多个带宽类型，不同的带宽类型间用逗号分隔。
  --associate_instance_id
    optional    array<string>    query    根据associate_instance_id过滤
  --associate_instance_type
    optional    array<string>    query    根据associate_instance_type过滤
     取值范围：PORT、NATGW、ELB、VPN、ELBV1
  --bandwidth.charge_mode
    optional    array<string>    query    根据charge_mode过滤
  --bandwidth.id
    optional    array<string>    query    根据id过滤
  --bandwidth.name
    optional    array<string>    query    根据name过滤
  --bandwidth.name_like
    optional    array<string>    query    根据name模糊过滤
  --bandwidth.share_type
    optional    array<string>    query    根据share_type过滤
  --bandwidth.size
    optional    array<integer>    query    根据size过滤
  --billing_info
    optional    array<string>    query    根据billing_info过滤
  --billing_mode
    optional    string    query    根据订单模式过滤, 
     取值范围：YEARLY_MONTHLY、PAY_PER_USE
  --description
    optional    array<string>    query    根据description过滤
  --enterprise_project_id
    optional    array<string>    query    根据enterprise_project_id过滤
  --fields
    optional    array<string>    query    显示，形式为"fields=id&fields=owner&..."
     支持字段：id/project_id/ip_version/type/public_ip_address/public_ipv6_address/network_type/status/description/created_at/updated_at/vnic/bandwidth/associate_instance_type/associate_instance_id/lock_status/billing_info/tags/enterprise_project_id/allow_share_bandwidth_types/public_border_group/alias/publicip_pool_name/publicip_pool_id
  --id
    optional    array<string>    query    根据id过滤
  --ip_version
    optional    array<integer>    query    根据ip_version过滤
     取值范围：4、6
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页
  --network_type
    optional    array<string>    query    根据network_type过滤
     取值范围：5_telcom、5_union、5_bgp、5_sbgp、5_ipv6、5_graybgp
  --offset
    optional    integer    query    分页查询起始的资源序号
  --public_border_group
    optional    array<string>    query    根据public_border_group过滤
  --public_ip_address
    optional    array<string>    query    根据public_ip_address过滤
  --public_ip_address_like
    optional    string    query    根据public_ip_address过滤，模糊搜索
  --public_ipv6_address
    optional    array<string>    query    根据public_ipv6_address过滤
  --public_ipv6_address_like
    optional    string    query    根据public_ipv6_address过滤，模糊搜索
  --publicip_pool_name
    optional    array<string>    query    根据publicip_pool_name过滤
     取值范围：5_telcom、5_union、5_bgp、5_sbgp、5_ipv6、5_graybgp、专属池名称等
  --sort_dir
    optional    string    query    排序方向
     取值范围：asc、desc
  --sort_key
    optional    string    query    排序，形式为"sort_key=id"
     支持字段：id/public_ip_address/public_ipv6_address/ip_version/created_at/updated_at/public_border_group
  --status
    optional    array<string>    query    根据status过滤
     取值范围：FREEZED、DOWN、ACTIVE、ERROR
  --type
    optional    array<string>    query    根据type过滤
     取值范围：EIP、DUALSTACK、DUALSTACK_SUBNET
     EIP: 弹性公网IP 
     DUALSTACK: 双栈IPV6 
     DUALSTACK_SUBNET: 双栈子网
  --vnic.device_id
    optional    array<string>    query    根据device_id过滤
  --vnic.device_owner
    optional    array<string>    query    根据device_owner过滤
  --vnic.device_owner_prefixlike
    optional    string    query    根据device_owner_prefixlike模糊搜索
  --vnic.instance_id
    optional    array<string>    query    根据instance_id过滤
  --vnic.instance_type
    optional    array<string>    query    根据instance_type过滤
  --vnic.port_id
    optional    array<string>    query    根据port_id过滤
  --vnic.private_ip_address
    optional    array<string>    query    根据private_ip_address过滤
  --vnic.private_ip_address_like
    optional    string    query    根据private_ip_address模糊搜索
  --vnic.vpc_id
    optional    array<string>    query    根据vpc_id过滤
```

## 请求示例

1. 执行 `hcloud EIP ListPublicips/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListPublicips/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alias": [
      "value1"
    ],
    "alias_like": "value",
    "allow_share_bandwidth_type_any": [
      "value1"
    ],
    "associate_instance_id": [
      "value1"
    ],
    "associate_instance_type": [
      "value1"
    ],
    "bandwidth.charge_mode": [
      "value1"
    ],
    "bandwidth.id": [
      "value1"
    ],
    "bandwidth.name": [
      "value1"
    ],
    "bandwidth.name_like": [
      "value1"
    ],
    "bandwidth.share_type": [
      "value1"
    ],
    "bandwidth.size": [
      "value1"
    ],
    "billing_info": [
      "value1"
    ],
    "billing_mode": "value",
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_type": [
      "value1"
    ],
    "offset": 1,
    "public_border_group": [
      "value1"
    ],
    "public_ip_address": [
      "value1"
    ],
    "public_ip_address_like": "value",
    "public_ipv6_address": [
      "value1"
    ],
    "public_ipv6_address_like": "value",
    "publicip_pool_name": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "vnic.device_id": [
      "value1"
    ],
    "vnic.device_owner": [
      "value1"
    ],
    "vnic.device_owner_prefixlike": "value",
    "vnic.instance_id": [
      "value1"
    ],
    "vnic.instance_type": [
      "value1"
    ],
    "vnic.port_id": [
      "value1"
    ],
    "vnic.private_ip_address": [
      "value1"
    ],
    "vnic.private_ip_address_like": "value",
    "vnic.vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud EIP ListPublicips/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  publicips.[N].id
    string    功能说明：弹性公网IP唯一标识
  publicips.[N].project_id
    string    功能说明：项目ID
  publicips.[N].ip_version
    integer    功能说明：IP版本信息
    取值范围：4表示公网IP地址为public_ip_address地址;6表示公网IP地址为public_ipv6_address地址"
  publicips.[N].public_ip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  publicips.[N].public_ipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  publicips.[N].network_type
    string    废弃，功能由publicip_pool_name继承，默认不显示。功能说明：弹性公网IP的网络类型
  publicips.[N].status
    string    功能说明：弹性公网IP的状态
     取值范围：冻结FREEZED，绑定失败BIND_ERROR，绑定中BINDING，释放中PENDING_DELETE， 创建中PENDING_CREATE，创建中NOTIFYING，释放中NOTIFY_DELETE，更新中PENDING_UPDATE， 未绑定DOWN ，绑定ACTIVE，绑定ELB，绑定VPN，失败ERROR。
  publicips.[N].description
    string    功能说明：弹性公网IP描述信息
    约束：用户以自定义方式标识资源，系统不感知
  publicips.[N].public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：publicip只能绑定该字段相同的资源
  publicips.[N].created_at
    string    功能说明：资源创建UTC时间
    格式:yyyy-MM-ddTHH:mm:ssZ
  publicips.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式:yyyy-MM-ddTHH:mm:ssZ
  publicips.[N].type
    string    功能说明：弹性公网IP类型
  publicips.[N].vnic.private_ip_address
    string    功能说明：私网IP地址
  publicips.[N].vnic.device_id
    string    功能说明：端口所属设备ID
    约束：不支持设置和更新,由系统自动维护
  publicips.[N].vnic.device_owner
    string    功能说明：设备所属
    取值范围：合法设备所属,如network:dhcp、network:VIP_PORT、network:router_interface_distributed、network:router_centralized_snat
    约束：不支持设置和更新,由系统自动维护
  publicips.[N].vnic.vpc_id
    string    功能说明：虚拟私有云ID
  publicips.[N].vnic.port_id
    string    功能说明：端口ID
  publicips.[N].vnic.port_profile
    string    功能说明：端口profile信息
  publicips.[N].vnic.mac
    string    功能说明：端口MAC地址
    约束：由系统分配,不支持指定
  publicips.[N].vnic.vtep
    string    功能说明：VTEP IP
  publicips.[N].vnic.vni
    string    功能说明：VXLAN ID
  publicips.[N].vnic.instance_id
    string    功能说明：端口所属实例ID,例如RDS实例ID
    约束：不支持设置和更新,由系统自动维护
  publicips.[N].vnic.instance_type
    string    功能说明：端口所属实例类型,例如“RDS”
    约束：不支持设置和更新,由系统自动维护
  publicips.[N].bandwidth.id
    string    带宽ID
  publicips.[N].bandwidth.size
    integer    功能描述：带宽大小
    取值范围：默认5Mbit/s~2000Mbit/s
  publicips.[N].bandwidth.share_type
    string    功能说明：带宽类型,标识是否是共享带宽
    取值范围：PER，WHOLE。
      PER：独享带宽
      WHOLE：共享带宽
    约束：其中IPv6暂不支持WHOLE类型带宽。
  publicips.[N].bandwidth.charge_mode
    string    功能说明：按流量计费还是按带宽计费
    取值范围：
    bandwidth：按带宽计费
    traffic：按流量计费
    95peak_plus：按增强型95计费
  publicips.[N].bandwidth.name
    string    功能说明：带宽名称
    取值范围：1-64个字符,支持数字、字母、中文、_(下划线)、-(中划线)、.(点)
  publicips.[N].bandwidth.billing_info
    string    功能说明：账单信息。如果billinginfo不为空，说明是包周期的带宽
  publicips.[N].enterprise_project_id
    string    功能说明：企业项目ID。最大长度36字节,带“-”连字符的UUID格式,或者是字符串“0”。创建弹性公网IP时,给弹性公网IP绑定企业项目ID。
  publicips.[N].billing_info
    string    功能说明：公网IP的订单信息
    约束：包周期才会有订单信息，按需资源此字段为空
  publicips.[N].lock_status
    string    功能说明：记录公网IP当前的冻结状态
    约束：metadata类型，标识欠费冻结、公安冻结
    取值范围：police，locked
  publicips.[N].associate_instance_type
    string    功能说明：公网IP绑定的实例类型
    取值范围：PORT、NATGW、ELB、ELBV1、VPN、null
  publicips.[N].associate_instance_id
    string    功能说明：公网IP绑定的实例ID
  publicips.[N].publicip_pool_id
    string    功能说明：公网IP所属网络的ID。publicip_pool_name对应的网络ID
  publicips.[N].publicip_pool_name
    string    功能说明：弹性公网IP的网络类型, 包括公共池类型，如5_bgp/5_sbgp...，和用户购买的专属池。
    专属池见publcip_pool相关接口
  publicips.[N].alias
    string    功能说明：弹性公网IP名称
  publicips.[N].profile.local_network_port
    string    公网IP附属的5_xxx网络（如5_bgp）中的port_id
  publicips.[N].profile.standalone
    boolean    标识公网IP是否是和虚机一起创建的。true-独立创建；false-和虚机一起创建
  publicips.[N].profile.notify_status
    string    云服务标识公网IP创建进度, EIP服务内部使用。
  publicips.[N].profile.create_time
    string    公网IP创建时间
  publicips.[N].profile.fake_network_type
    boolean    该字段仅仅用于表示eip的bgp类型是否是真实的静态sbgp * 1. 如果为true，则该eip可以切换bgp类型 * 2. 如果为false，则该eip不可以切换bgp类型
  publicips.[N].profile.create_source
    string    标识IP是和哪类资源一起购买的
  publicips.[N].profile.ecs_id
    string    标识和公网IP一起购买的ecs的id
  publicips.[N].profile.lock_status
    string    公网IP加锁状态, eg:"POLICE,LOCKED"。POLICE-公安冻结；LOCKED-普通冻结；普通冻结细分状态：ARREAR-欠费；DELABLE-可删除；
  publicips.[N].profile.freezed_status
    string    公网IP冻结状态。
  publicips.[N].profile.bandwith_info.bandwidth_name
    string    - 功能说明：带宽名称
  publicips.[N].profile.bandwith_info.bandwidth_number
    integer    - 功能说明：带宽大小
  publicips.[N].profile.bandwith_info.bandwidth_type
    string    - 功能说明：带宽类型
  publicips.[N].profile.bandwith_info.bandwidth_id
    string    - 功能说明：带宽id
  publicips.[N].fake_network_type
    boolean    默认不显示。该字段仅仅用于表示eip的bgp类型是否是真实的静态sbgp * 1. 如果为true，则该eip可以切换bgp类型 * 2. 如果为false，则该eip不可以切换bgp类型
  publicips.[N].tags.[N]
    array<string>    默认不显示。用户标签
  publicips.[N].associate_instance_metadata
    string    默认不显示。记录实例的更上一层归属。例如associate_instance_type为PORT，此字段记录PORT的device_id和device_owner信息。仅有限场景记录。
  publicips.[N].associate_mode
    string    默认不显示。开启支持直通模式后展示，表示直通模式的标识。
  publicips.[N].allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该
              publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  publicips.[N].cascade_delete_by_instance
    boolean    默认不显示。表示该eip是否支持与实例同步删除。
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
  total_count
    integer    公网IP总条目数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "0490aeae-ab8f-4764-b012-45645e9c0aa9",
    "previous_marker": "0490aeae-ab8f-4764-b012-45645e9c0aa9"
  },
  "publicips": [
    {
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
  ],
  "request_id": "c4962d006b34af3c2343de7f88ef65e3",
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
