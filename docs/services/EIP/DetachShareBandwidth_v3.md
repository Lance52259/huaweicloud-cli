# DetachShareBandwidth

共享带宽移出弹性公网IP

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/eip/publicips/{{publicip_id}}/detach-share-bandwidth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicip_id
    required    string    path    弹性公网ID
  --publicip.bandwidth.charge_mode
    optional    string    body    - 功能说明：带宽计费模式
  --publicip.bandwidth.name
    optional    string    body    - 功能说明：带宽名称
  --publicip.bandwidth.size
    optional    integer    body    - 功能说明：带宽大小
```

## 请求示例

1. 执行 `hcloud EIP DetachShareBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP DetachShareBandwidth/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "publicip": {
      "bandwidth": {
        "charge_mode": "value",
        "name": "value",
        "size": 1
      }
    }
  },
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  }
}
```

```bash
hcloud EIP DetachShareBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip.id
    string    - 功能说明：弹性公网IP的唯一标识
  publicip.project_id
    string    - 功能说明：项目ID
  publicip.ip_version
    integer    - 功能说明: 弹性公网IP版本号
    - 取值范围: 4、6
      - 4表示公网IP地址为public_ip_address地址
      - 6表示公网IP地址为public_ipv6_address地址
  publicip.public_ip_address
    string    - 功能说明: 弹性公网IPv4地址
  publicip.public_ipv6_address
    string    - 功能说明: 弹性公网IPv6地址
  publicip.status
    string    - 功能说明：弹性公网IP的状态
    - 取值范围：FREEZED，DOWN，ACTIVE，ERROR。
      - FREEZED表示弹性公网IP处于冻结状态
      - DOWN表示弹性公网IP未绑定实例
      - ACTIVE表示弹性公网IP绑定实例，正在使用中
      - ERROR表示弹性公网IP状态异常
  publicip.description
    string    - 功能说明：弹性公网IP的描述信息
    - 约束：用户以自定义方式标识资源，系统不感知
  publicip.created_at
    string    - 功能说明：弹性公网IP的创建时间
    - 约束：UTC时间格式（2018-12-25T10:07:24Z）
  publicip.updated_at
    string    - 功能说明：弹性公网IP最近的更新时间
    - 约束：UTC时间格式（2018-12-25T10:09:20Z）
  publicip.type
    string    - 功能说明：弹性公网IP的类型
    - 取值范围：EIP，DUALSTACK
  publicip.vnic.private_ip_address
    string    - 功能说明：PORT的内网地址
  publicip.vnic.device_id
    string    - 功能说明：PORT的device_id
    - 约束：存在PORT时，此字段associate_instance_id相同，都为实例ID
  publicip.vnic.device_owner
    string    - 功能说明：PORT的device_owner
    - 约束：存在PORT时，此字段和associate_instance_type都可区分实例类型
  publicip.vnic.vtep
    string    - 功能说明：VTEP IP
  publicip.vnic.vni
    string    - 功能说明：VXLAN ID
  publicip.vnic.vpc_id
    string    - 功能说明：PORT所在VPC的ID
  publicip.vnic.port_id
    string    - 功能说明：PORT的唯一标识
  publicip.vnic.port_profile
    string    - 功能说明：端口profile信息
  publicip.vnic.mac
    string    - 功能说明：PORT的MAC信息
  publicip.vnic.instance_id
    string    - 功能说明：PORT的使用者，不同于device_id的归属者。举例：vip port的device_owner为vip，但是这个port实际使用者可能是虚机或其他
  publicip.vnic.instance_type
    string    - 功能说明：标记PORT使用者，与instance_id组合使用
  publicip.bandwidth.id
    string    - 功能说明：带宽ID
  publicip.bandwidth.size
    integer    - 功能说明：带宽大小
  publicip.bandwidth.share_type
    string    - 功能说明：类型
     "WHOLE"为共享带宽，"PER"为独占带宽
  publicip.bandwidth.charge_mode
    string    - 功能说明：带宽计费模式
  publicip.bandwidth.name
    string    - 功能说明：带宽名称
  publicip.bandwidth.billing_info
    string    - 功能说明：带宽的订单信息
  publicip.enterprise_project_id
    string    - 功能说明：弹性公网IP的企业项目ID
  publicip.billing_info
    string    - 功能说明：弹性公网IP的订单信息
    - 约束：包周期才会有订单信息，按需资源此字段为空
  publicip.lock_status
    string    - 功能说明：记录弹性公网IP当前的冻结状态
    - 约束：metadata类型，标识欠费冻结、公安冻结
  publicip.associate_instance_type
    string    - 功能说明：弹性公网IP绑定的实例类型
    - 取值范围：PORT、NATGW、ELB、ELBV1、VPN
  publicip.associate_instance_id
    string    - 功能说明：弹性公网IP绑定的实例ID
  publicip.publicip_pool_id
    string    - 功能说明：弹性公网IP所属网络的ID。publicip_pool_name对应的网络ID
  publicip.publicip_pool_name
    string    - 功能说明：弹性公网IP的网络类型，
    包括公共池类型，如5_bgp/5_sbgp...，和用户购买的专属池。专属池见publcip_pool相关接口
  publicip.alias
    string    - 功能说明：弹性公网IP别名
  publicip.public_border_group
    string    - 功能说明：中心还是边缘。中心CENTER，边缘为各边缘az名称
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip": {
    "alias": null,
    "associate_instance_id": null,
    "associate_instance_type": null,
    "bandwidth": {
      "billing_info": "",
      "charge_mode": "bandwidth",
      "id": "c7cd5c85-491f-4423-a691-7c74d28c4fc1",
      "name": "bandwidth-test",
      "share_type": "PER",
      "size": 5
    },
    "billing_info": null,
    "created_at": "2020-07-10T10:10:18Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "1175ec9b-852d-4769-bf33-35c5be432cfe",
    "ip_version": 4,
    "lock_status": null,
    "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
    "public_border_group": null,
    "public_ip_address": "10.246.165.44",
    "public_ipv6_address": null,
    "publicip_pool_id": null,
    "publicip_pool_name": "5_bgp",
    "status": "ACTIVE",
    "type": "EIP",
    "updated_at": "2020-07-11T05:03:25Z",
    "vnic": {
      "device_id": "cc03e7f7-b820-4a2e-b243-8022daabf0cf",
      "device_owner": "compute:br-iaas-odin1a",
      "instance_id": "",
      "instance_type": "",
      "mac": "fa:16:3e:7a:5f:db",
      "port_id": "fb68a8e1-b93e-4100-8735-6d6b0a6a0eb5",
      "port_profile": "",
      "private_ip_address": "192.168.3.222",
      "vni": "435405",
      "vpc_id": "ac17491b-0769-4d96-b883-6d6295f6afad",
      "vtep": "18.8.152.158"
    }
  },
  "request_id": "db4b975a79d1da86dda3d02054f11e16"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
