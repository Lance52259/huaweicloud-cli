# CreateP2cVgw

创建终端入云VPN网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --p2c_vpn_gateway
    required    string    body    P2C网关请求对象
  --p2c_vpn_gateway.connect_subnet
    required    string    body    P2C VPN网关所使用的VPC子网ID。标准的UUID
  --p2c_vpn_gateway.vpc_id
    required    string    body    P2C VPN网关所连接的VPC的ID。标准UUID
  --p2c_vpn_gateway.availability_zone_ids.[N]
    optional    array<string>    body    不填时自动为P2C VPN网关选择可用区。如果需要指定可用区可以通过查询VPN网关可用区查询可用区列表
  --p2c_vpn_gateway.eip.bandwidth_name
    optional    string    body    带宽名称
  --p2c_vpn_gateway.eip.bandwidth_size
    optional    integer    body    带宽大小Mbit/s。flavor为Professional1时，取值不能大于300
  --p2c_vpn_gateway.eip.charge_mode
    optional    string    body    功能说明：按流量计费还是按带宽计费
     取值范围：bandwidth，traffic
  --p2c_vpn_gateway.eip.id
    optional    string    body    功能说明：公网IP的唯一标识
  --p2c_vpn_gateway.eip.type
    optional    string    body    功能说明：EIP的类型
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
  --p2c_vpn_gateway.enterprise_project_id
    optional    string    body    企业项目ID
  --p2c_vpn_gateway.flavor
    optional    string    body    P2C VPN网关的规格类型
  --p2c_vpn_gateway.max_connection_number
    optional    integer    body    最大并发客户端连接数，且不超过规格的最大连接数
  --p2c_vpn_gateway.name
    optional    string    body    P2C VPN网关名称。1-64字符，中文、英文、数字包含下划线
  --p2c_vpn_gateway.tags.[N].key
    optional    string    body    标签的key
  --p2c_vpn_gateway.tags.[N].value
    optional    string    body    标签的value
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN CreateP2cVgw --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateP2cVgw --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "p2c_vpn_gateway": {
      "availability_zone_ids": [
        {}
      ],
      "connect_subnet": "string",
      "eip": {
        "bandwidth_name": "string",
        "bandwidth_size": 0,
        "charge_mode": "bandwidth",
        "id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
        "type": "5_bgp"
      },
      "enterprise_project_id": "string",
      "flavor": "Professional1",
      "max_connection_number": 0,
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vpc_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN CreateP2cVgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  p2c_vpn_gateway
    string    P2C VPN网关对象
  p2c_vpn_gateway.id
    string    P2C VPN网关ID
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "p2c_vpn_gateway": {
    "id": "string"
  },
  "request_id": "string"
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
