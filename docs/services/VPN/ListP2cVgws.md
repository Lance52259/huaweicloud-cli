# ListP2cVgws

查询P2C VPN网关列表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
```

## 请求示例

```bash
hcloud VPN ListP2cVgws --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  p2c_vpn_gateways
    array    网关信息
  p2c_vpn_gateways.admin_state_up
    boolean    冻结状态
  p2c_vpn_gateways.applied_at
    string    生效时间
  p2c_vpn_gateways.availability_zone_ids
    array    可用区列表
  p2c_vpn_gateways.connect_subnet
    string    P2C VPN网关所使用的VPC子网ID
  p2c_vpn_gateways.created_at
    string    创建时间
  p2c_vpn_gateways.current_connection_number
    integer    当前建连的客户端连接数
  p2c_vpn_gateways.eip
    string    网关绑定的EIP信息
  p2c_vpn_gateways.eip.bandwidth_billing_info
    string    带宽订单信息
  p2c_vpn_gateways.eip.bandwidth_id
    string    功能说明：带宽ID
  p2c_vpn_gateways.eip.bandwidth_name
    string    带宽名称
  p2c_vpn_gateways.eip.bandwidth_size
    integer    带宽大小Mbit/s，flavor为Professional1时，取值不能大于300
  p2c_vpn_gateways.eip.charge_mode
    string    功能说明：按流量计费还是按带宽计费
     取值范围：bandwidth，traffic
  p2c_vpn_gateways.eip.id
    string    功能说明：公网IP的唯一标识
  p2c_vpn_gateways.eip.ip_address
    string    功能说明: 公网IPv4地址
  p2c_vpn_gateways.eip.ip_billing_info
    string    功能说明：公网IP的订单信息
    约束：包周期才会有订单信息，按需资源此字段为空
  p2c_vpn_gateways.eip.ip_version
    integer    功能说明: 公网IP版本号
     取值范围：4
  p2c_vpn_gateways.eip.share_type
    string    功能说明：类型
     "WHOLE"为共享带宽，"PER"为独占带宽
  p2c_vpn_gateways.eip.type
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
  p2c_vpn_gateways.enterprise_project_id
    string    企业项目ID
  p2c_vpn_gateways.flavor
    string    P2C VPN网关的规格类型
  p2c_vpn_gateways.frozen_effect
    integer    冻结场景：0未冻结；1 冻结可删除；2冻结不可删除
  p2c_vpn_gateways.id
    string    P2C VPN网关ID
  p2c_vpn_gateways.max_connection_number
    integer    配置的最大并发客户端连接数
  p2c_vpn_gateways.name
    string    P2C VPN网关名称
  p2c_vpn_gateways.order_id
    string    订单Id
  p2c_vpn_gateways.status
    string    P2C VPN网关状态
  p2c_vpn_gateways.tags
    array    标签
  p2c_vpn_gateways.tags.key
    string    标签的key
  p2c_vpn_gateways.tags.value
    string    标签的value
  p2c_vpn_gateways.updated_at
    string    更新时间
  p2c_vpn_gateways.upgrade_info
    string    升级信息
  p2c_vpn_gateways.version
    string    网关版本
  p2c_vpn_gateways.vpc_id
    string    P2C VPN网关所连接的VPC的ID
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  request_id
    string    请求ID
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "p2c_vpn_gateways": [
    {
      "admin_state_up": true,
      "applied_at": "string",
      "availability_zone_ids": [
        "string"
      ],
      "connect_subnet": "string",
      "created_at": "string",
      "current_connection_number": 0,
      "eip": {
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
      "flavor": "string",
      "frozen_effect": 0,
      "id": "string",
      "max_connection_number": 0,
      "name": "string",
      "order_id": "string",
      "status": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string",
      "upgrade_info": "ready",
      "version": "string",
      "vpc_id": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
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
