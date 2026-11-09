# UpdateVgw

根据VPN网关ID，更新指定的VPN网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vpn-gateways/{{vgw_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vgw_id
    required    string    path    VPN网关实例ID
  --vpn_gateway
    required    string    body    VPN网关
  --vpn_gateway.eip_id_1
    optional    string    body    有效的EIP的ID，表示绑定新的EIP作为双活VPN网关使用的第一个EIP或主备VPN网关的主EIP。
  --vpn_gateway.eip_id_2
    optional    string    body    有效的EIP的ID，表示绑定新的EIP作为双活VPN网关使用的第二个EIP或主备VPN网关的备EIP。
  --vpn_gateway.local_subnets.[N]
    optional    array<string>    body    本端子网
  --vpn_gateway.local_subnets_v6.[N]
    optional    array<string>    body    使能ipv6的本端子网
  --vpn_gateway.name
    optional    string    body    网关名称
  --vpn_gateway.policy_template
    optional    string    body    策略模板
  --vpn_gateway.policy_template.ike_policy
    optional    string    body    ike 策略对象
  --vpn_gateway.policy_template.ike_policy.authentication_algorithm
    optional    string    body    加密算法
  --vpn_gateway.policy_template.ike_policy.dh_group
    optional    string    body    DH密钥组
  --vpn_gateway.policy_template.ike_policy.encryption_algorithm
    optional    string    body    加密算法
  --vpn_gateway.policy_template.ike_policy.lifetime_seconds
    optional    integer    body    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  --vpn_gateway.policy_template.ipsec_policy
    optional    string    body    ipsec 策略对象
  --vpn_gateway.policy_template.ipsec_policy.authentication_algorithm
    optional    string    body    加密算法
  --vpn_gateway.policy_template.ipsec_policy.encryption_algorithm
    optional    string    body    加密算法
  --vpn_gateway.policy_template.ipsec_policy.lifetime_seconds
    optional    integer    body    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  --vpn_gateway.policy_template.ipsec_policy.pfs
    optional    string    body    PFS使用的DH密钥组
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN UpdateVgw --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN UpdateVgw --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpn_gateway": {
      "eip_id_1": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
      "eip_id_2": "4d3e6ad3-5c54-403d-8a68-1bcfbf780cbc",
      "local_subnets": [
        {}
      ],
      "local_subnets_v6": [
        {}
      ],
      "name": "string",
      "policy_template": {
        "ike_policy": {
          "authentication_algorithm": "sha2-256",
          "dh_group": "group15",
          "encryption_algorithm": "aes-128",
          "lifetime_seconds": 86400
        },
        "ipsec_policy": {
          "authentication_algorithm": "sha2-256",
          "encryption_algorithm": "aes-128",
          "lifetime_seconds": 3600,
          "pfs": "group14"
        }
      }
    }
  },
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN UpdateVgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpn_gateway
    string    VPN网关对象
  vpn_gateway.id
    string    VPN网关ID
  vpn_gateway.name
    string    VPN网关名称
  vpn_gateway.attachment_type
    string    关联模式
  vpn_gateway.ip_version
    string    网关的IP协议版本
  vpn_gateway.certificate_id
    string    证书ID
  vpn_gateway.er_id
    string    VPN网关所连接的ER实例的ID
  vpn_gateway.vpc_id
    string    VPN网关所连接的VPC的ID
  vpn_gateway.local_subnets.[N]
    array<string>    本端子网
  vpn_gateway.local_subnets_v6.[N]
    array<string>    使能ipv6的本端子网
  vpn_gateway.connect_subnet
    string    VPN网关所使用的VPC子网ID
  vpn_gateway.network_type
    string    VPN网关的网络类型，默认为公网(public)
  vpn_gateway.access_vpc_id
    string    VPN网关北向接入VPC ID，不填时默认使用vpc_id字段的值
  vpn_gateway.access_subnet_id
    string    VPN网关北向接入VPC中的接入子网ID
  vpn_gateway.access_private_ip_1
    string    私网类型VPN网关的接入私网IP，VPN网关使用该私网IP与对端网关建连。双活网关表示使用的第一个私网地址，主备表示主私网地址。
  vpn_gateway.access_private_ip_2
    string    私网类型VPN网关的接入私网IP，VPN网关使用该私网IP与对端网关建连。双活网关表示使用的第二个私网地址，主备表示备私网地址。
  vpn_gateway.bgp_asn
    integer    bgp所使用的asn号
  vpn_gateway.flavor
    string    VPN网关的规格类型
  vpn_gateway.availability_zone_ids.[N]
    array<string>    可用区列表
  vpn_gateway.connection_number
    integer    最大可创建的VPN连接数
  vpn_gateway.used_connection_number
    integer    当前已经使用的VPN连接数
  vpn_gateway.used_connection_group
    integer    当前已经使用的VPN连接组个数
  vpn_gateway.enterprise_project_id
    string    企业项目ID
  vpn_gateway.ha_mode
    string    ha模式
  vpn_gateway.eip1
    string    双活VPN网关表示使用的第一个EIP，主备VPN网关表示主EIP
  vpn_gateway.eip1.id
    string    功能说明：公网IP的唯一标识
  vpn_gateway.eip1.ip_version
    integer    功能说明: 公网IP版本号
     取值范围：4
  vpn_gateway.eip1.ip_billing_info
    string    功能说明：公网IP的订单信息
    约束：包周期才会有订单信息，按需资源此字段为空
  vpn_gateway.eip1.type
    string    功能说明：EIP的类型
     取值范围：5_bgp（全动态BGP），5_sbgp（静态BGP）
     华南-广州：5_bgp、5_sbgp
     华东-上海一：5_bgp、5_sbgp
     华东-上海二：5_bgp、5_sbgp
     华北-北京一：5_bgp、5_sbgp
     中国-香港：5_bgp
     亚太-曼谷：5_bgp
     亚太-新加坡：5_bgp
     非洲-约翰内斯堡：5_bgp
     西南-贵阳一：5_bgp、5_sbgp
     华北-北京四：5_bgp、5_sbgp
     拉美-圣地亚哥：5_bgp
     拉美-圣保罗一：5_bgp
     拉美-墨西哥城一：5_bgp
     拉美-布宜诺斯艾利一：5_bgp
     拉美-利马一：5_bgp
     拉美-圣地亚哥二： 5_bgp
    约束：必须是系统具体支持的类型。
  vpn_gateway.eip1.ip_address
    string    功能说明: 公网IPv4地址
  vpn_gateway.eip1.charge_mode
    string    功能说明：按流量计费还是按带宽计费
     取值范围：
     bandwidth：按带宽计费
     traffic：按流量计费
     95peak_plus：按增强型95计费
  vpn_gateway.eip1.bandwidth_id
    string    功能说明：带宽ID
  vpn_gateway.eip1.bandwidth_size
    integer    带宽大小Mbit/s，flavor为V300时，取值不能大于300，flavor为V1G时，取值不能大于1000
  vpn_gateway.eip1.bandwidth_name
    string    带宽名称
  vpn_gateway.eip1.bandwidth_billing_info
    string    带宽订单信息
  vpn_gateway.eip1.share_type
    string    功能说明：类型
     "WHOLE"为共享带宽，"PER"为独占带宽
  vpn_gateway.eip2
    string    双活VPN网关表示使用的第二个EIP，主备VPN网关表示备EIP
  vpn_gateway.eip2.id
    string    功能说明：公网IP的唯一标识
  vpn_gateway.eip2.ip_version
    integer    功能说明: 公网IP版本号
     取值范围：4
  vpn_gateway.eip2.ip_billing_info
    string    功能说明：公网IP的订单信息
    约束：包周期才会有订单信息，按需资源此字段为空
  vpn_gateway.eip2.type
    string    功能说明：EIP的类型
     取值范围：5_bgp（全动态BGP），5_sbgp（静态BGP）
     华南-广州：5_bgp、5_sbgp
     华东-上海一：5_bgp、5_sbgp
     华东-上海二：5_bgp、5_sbgp
     华北-北京一：5_bgp、5_sbgp
     中国-香港：5_bgp
     亚太-曼谷：5_bgp
     亚太-新加坡：5_bgp
     非洲-约翰内斯堡：5_bgp
     西南-贵阳一：5_bgp、5_sbgp
     华北-北京四：5_bgp、5_sbgp
     拉美-圣地亚哥：5_bgp
     拉美-圣保罗一：5_bgp
     拉美-墨西哥城一：5_bgp
     拉美-布宜诺斯艾利一：5_bgp
     拉美-利马一：5_bgp
     拉美-圣地亚哥二： 5_bgp
    约束：必须是系统具体支持的类型。
  vpn_gateway.eip2.ip_address
    string    功能说明: 公网IPv4地址
  vpn_gateway.eip2.charge_mode
    string    功能说明：按流量计费还是按带宽计费
     取值范围：
     bandwidth：按带宽计费
     traffic：按流量计费
     95peak_plus：按增强型95计费
  vpn_gateway.eip2.bandwidth_id
    string    功能说明：带宽ID
  vpn_gateway.eip2.bandwidth_size
    integer    带宽大小Mbit/s，flavor为V300时，取值不能大于300，flavor为V1G时，取值不能大于1000
  vpn_gateway.eip2.bandwidth_name
    string    带宽名称
  vpn_gateway.eip2.bandwidth_billing_info
    string    带宽订单信息
  vpn_gateway.eip2.share_type
    string    功能说明：类型
     "WHOLE"为共享带宽，"PER"为独占带宽
  vpn_gateway.created_at
    string    创建时间
  vpn_gateway.updated_at
    string    更新时间
  vpn_gateway.policy_template
    string    策略模板
  vpn_gateway.policy_template.ike_policy
    string    ike 策略对象
  vpn_gateway.policy_template.ike_policy.encryption_algorithm
    string    加密算法
  vpn_gateway.policy_template.ike_policy.dh_group
    string    DH密钥组
  vpn_gateway.policy_template.ike_policy.authentication_algorithm
    string    认证算法
  vpn_gateway.policy_template.ike_policy.lifetime_seconds
    integer    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  vpn_gateway.policy_template.ipsec_policy
    string    ipsec 策略对象
  vpn_gateway.policy_template.ipsec_policy.authentication_algorithm
    string    认证算法
  vpn_gateway.policy_template.ipsec_policy.encryption_algorithm
    string    加密算法
  vpn_gateway.policy_template.ipsec_policy.pfs
    string    DH密钥组
  vpn_gateway.policy_template.ipsec_policy.lifetime_seconds
    integer    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  vpn_gateway.tags.[N].key
    string    标签的key
  vpn_gateway.tags.[N].value
    string    标签的value
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "vpn_gateway": {
    "access_private_ip_1": "string",
    "access_private_ip_2": "string",
    "access_subnet_id": "string",
    "access_vpc_id": "string",
    "attachment_type": "vpc",
    "availability_zone_ids": [
      "string"
    ],
    "bgp_asn": 0,
    "certificate_id": "string",
    "connect_subnet": "string",
    "connection_number": 0,
    "created_at": "string",
    "eip1": {
      "bandwidth_billing_info": "string",
      "bandwidth_id": "cff40e5e-4473-4b1e-95f2-7366077bf097",
      "bandwidth_name": "string",
      "bandwidth_size": 0,
      "charge_mode": "traffic",
      "id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
      "ip_address": "192.168.9.8",
      "ip_billing_info": "billinginfo",
      "ip_version": 0,
      "share_type": "PER",
      "type": "5_telcom"
    },
    "eip2": {
      "bandwidth_billing_info": "string",
      "bandwidth_id": "cff40e5e-4473-4b1e-95f2-7366077bf097",
      "bandwidth_name": "string",
      "bandwidth_size": 0,
      "charge_mode": "traffic",
      "id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
      "ip_address": "192.168.9.8",
      "ip_billing_info": "billinginfo",
      "ip_version": 0,
      "share_type": "PER",
      "type": "5_telcom"
    },
    "enterprise_project_id": "string",
    "er_id": "string",
    "flavor": "string",
    "ha_mode": "string",
    "id": "string",
    "ip_version": "ipv4",
    "local_subnets": [
      "string"
    ],
    "local_subnets_v6": [
      "string"
    ],
    "name": "string",
    "network_type": "public",
    "policy_template": {
      "ike_policy": {
        "authentication_algorithm": "string",
        "dh_group": "group15",
        "encryption_algorithm": "aes-128",
        "lifetime_seconds": 86400
      },
      "ipsec_policy": {
        "authentication_algorithm": "string",
        "encryption_algorithm": "aes-128",
        "lifetime_seconds": 3600,
        "pfs": "group15"
      }
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "string",
    "used_connection_group": 0,
    "used_connection_number": 0,
    "vpc_id": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
