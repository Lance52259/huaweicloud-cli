# DetachBatchPublicIp

共享带宽批量移出弹性公网IP

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/eip/publicips/detach-share-bandwidth`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publicips.[N].bandwidth.charge_mode
    optional    string    body    - 功能说明：带宽计费模式
  --publicips.[N].bandwidth.name
    optional    string    body    - 功能说明：带宽名称
  --publicips.[N].bandwidth.size
    optional    integer    body    - 功能说明：带宽大小
  --publicips.[N].publicip_id
    optional    string    body    - 功能说明：EIP ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EIP DetachBatchPublicIp/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP DetachBatchPublicIp/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publicips": [
      {
        "bandwidth": {
          "charge_mode": "bandwidth",
          "name": "bandwidth-test",
          "size": "5"
        },
        "publicip_id": "bandwidth-test"
      }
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
hcloud EIP DetachBatchPublicIp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicips.[N].statusCode
    integer    响应码
  publicips.[N].publicip.id
    string    - 功能说明：弹性公网IP的唯一标识
  publicips.[N].publicip.project_id
    string    - 功能说明：项目ID
  publicips.[N].publicip.ip_version
    integer    - 功能说明: 弹性公网IP版本号
    - 取值范围: 4、6
      - 4表示公网IP地址为public_ip_address地址
      - 6表示公网IP地址为public_ipv6_address地址
  publicips.[N].publicip.public_ip_address
    string    - 功能说明: 弹性公网IPv4地址
  publicips.[N].publicip.public_ipv6_address
    string    - 功能说明: 弹性公网IPv6地址
  publicips.[N].publicip.status
    string    - 功能说明：弹性公网IP的状态
    - 取值范围：FREEZED，DOWN，ACTIVE，ERROR。
      - FREEZED表示弹性公网IP处于冻结状态
      - DOWN表示弹性公网IP未绑定实例
      - ACTIVE表示弹性公网IP绑定实例，正在使用中
      - ERROR表示弹性公网IP状态异常
  publicips.[N].publicip.description
    string    - 功能说明：弹性公网IP的描述信息
    - 约束：用户以自定义方式标识资源，系统不感知
  publicips.[N].publicip.created_at
    string    - 功能说明：弹性公网IP的创建时间
    - 约束：UTC时间格式（2018-12-25T10:07:24Z）
  publicips.[N].publicip.updated_at
    string    - 功能说明：弹性公网IP最近的更新时间
    - 约束：UTC时间格式（2018-12-25T10:09:20Z）
  publicips.[N].publicip.type
    string    - 功能说明：弹性公网IP的类型
    - 取值范围：EIP，DUALSTACK
  publicips.[N].publicip.vnic.private_ip_address
    string    - 功能说明：PORT的内网地址
  publicips.[N].publicip.vnic.device_id
    string    - 功能说明：PORT的device_id
    - 约束：存在PORT时，此字段associate_instance_id相同，都为实例ID
  publicips.[N].publicip.vnic.device_owner
    string    - 功能说明：PORT的device_owner
    - 约束：存在PORT时，此字段和associate_instance_type都可区分实例类型
  publicips.[N].publicip.vnic.vtep
    string    - 功能说明：VTEP IP
  publicips.[N].publicip.vnic.vni
    string    - 功能说明：VXLAN ID
  publicips.[N].publicip.vnic.vpc_id
    string    - 功能说明：PORT所在VPC的ID
  publicips.[N].publicip.vnic.port_id
    string    - 功能说明：PORT的唯一标识
  publicips.[N].publicip.vnic.port_profile
    string    - 功能说明：端口profile信息
  publicips.[N].publicip.vnic.mac
    string    - 功能说明：PORT的MAC信息
  publicips.[N].publicip.vnic.instance_id
    string    - 功能说明：PORT的使用者，不同于device_id的归属者。举例：vip port的device_owner为vip，但是这个port实际使用者可能是虚机或其他
  publicips.[N].publicip.vnic.instance_type
    string    - 功能说明：标记PORT使用者，与instance_id组合使用
  publicips.[N].publicip.bandwidth.id
    string    - 功能说明：带宽ID
  publicips.[N].publicip.bandwidth.size
    integer    - 功能说明：带宽大小
  publicips.[N].publicip.bandwidth.share_type
    string    - 功能说明：类型
     "WHOLE"为共享带宽，"PER"为独占带宽
  publicips.[N].publicip.bandwidth.charge_mode
    string    - 功能说明：带宽计费模式
  publicips.[N].publicip.bandwidth.name
    string    - 功能说明：带宽名称
  publicips.[N].publicip.bandwidth.billing_info
    string    - 功能说明：带宽的订单信息
  publicips.[N].publicip.enterprise_project_id
    string    - 功能说明：弹性公网IP的企业项目ID
  publicips.[N].publicip.billing_info
    string    - 功能说明：弹性公网IP的订单信息
    - 约束：包周期才会有订单信息，按需资源此字段为空
  publicips.[N].publicip.lock_status
    string    - 功能说明：记录弹性公网IP当前的冻结状态
    - 约束：metadata类型，标识欠费冻结、公安冻结
  publicips.[N].publicip.associate_instance_type
    string    - 功能说明：弹性公网IP绑定的实例类型
    - 取值范围：PORT、NATGW、ELB、ELBV1、VPN
  publicips.[N].publicip.associate_instance_id
    string    - 功能说明：弹性公网IP绑定的实例ID
  publicips.[N].publicip.publicip_pool_id
    string    - 功能说明：弹性公网IP所属网络的ID。publicip_pool_name对应的网络ID
  publicips.[N].publicip.publicip_pool_name
    string    - 功能说明：弹性公网IP的网络类型，
    包括公共池类型，如5_bgp/5_sbgp...，和用户购买的专属池。专属池见publcip_pool相关接口
  publicips.[N].publicip.alias
    string    - 功能说明：弹性公网IP别名
  publicips.[N].publicip.public_border_group
    string    - 功能说明：中心还是边缘。中心CENTER，边缘为各边缘az名称
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicips": [
    {
      "publicip": {
        "alias": "test",
        "associate_instance_id": null,
        "associate_instance_type": null,
        "bandwidth": {
          "billing_info": "",
          "charge_mode": "traffic",
          "id": "e6af636c-ea79-4c20-ba2f-402057ba7886",
          "name": "bandwidth-b8ff",
          "share_type": "WHOLE",
          "size": 5
        },
        "billing_info": null,
        "created_at": "2020-07-10T10:10:18Z",
        "description": "",
        "enterprise_project_id": "0",
        "id": "99c8a2df-9e90-48df-9132-e2216e659459",
        "ip_version": 4,
        "lock_status": null,
        "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
        "public_border_group": "center",
        "public_ip_address": "10.246.165.44",
        "public_ipv6_address": null,
        "publicip_pool_id": "ece62314-858c-4793-a768-346efca42131",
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
      "statusCode": 200
    },
    {
      "publicip": {
        "alias": "test",
        "associate_instance_id": null,
        "associate_instance_type": null,
        "bandwidth": {
          "billing_info": "",
          "charge_mode": "traffic",
          "id": "e6af636c-ea79-4c20-ba2f-402057ba7886",
          "name": "bandwidth-b8ff",
          "share_type": "WHOLE",
          "size": 5
        },
        "billing_info": null,
        "created_at": "2020-07-10T10:10:18Z",
        "description": "",
        "enterprise_project_id": "0",
        "id": "7b484d78-550a-4e92-8363-a34b5194ddcb",
        "ip_version": 4,
        "lock_status": null,
        "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
        "public_border_group": "center",
        "public_ip_address": "10.246.165.45",
        "public_ipv6_address": null,
        "publicip_pool_id": "ece62314-858c-4793-a768-346efca42131",
        "publicip_pool_name": "5_bgp",
        "status": "ACTIVE",
        "type": "EIP",
        "updated_at": "2020-07-11T05:03:25Z",
        "vnic": {
          "device_id": "cc03e7f7-b820-4a2e-b243-8022daabf0dd",
          "device_owner": "compute:br-iaas-odin1a",
          "instance_id": "",
          "instance_type": "",
          "mac": "fa:16:3e:7a:5f:cc",
          "port_id": "fb68a8e1-b93e-4100-8735-6d6b0a6a0eb6",
          "port_profile": "",
          "private_ip_address": "192.168.3.221",
          "vni": "435405",
          "vpc_id": "ac17491b-0769-4d96-b883-6d6295f6afad",
          "vtep": "18.8.152.158"
        }
      },
      "statusCode": 200
    }
  ],
  "request_id": "db4b975a79d1da86dda3d02054f11e16"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
