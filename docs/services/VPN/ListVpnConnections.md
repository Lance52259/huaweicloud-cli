# ListVpnConnections

查询VPN连接列表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eip_id
    optional    string    query    Eip ID
  --enterprise_project_id
    optional    array    query    企业项目id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
  --vgw_id
    optional    string    query    vgw ID
  --vgw_ip
    optional    string    query    VGW IP
  --vpn_id
    optional    string    query    VPN ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN ListVpnConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN ListVpnConnections --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "eip_id": "value",
    "enterprise_project_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "vgw_id": "value",
    "vgw_ip": "value",
    "vpn_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN ListVpnConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpn_connections.[N].id
    string    VPN连接ID
  vpn_connections.[N].name
    string    VPN连接名称
  vpn_connections.[N].status
    string    VPN连接状态
  vpn_connections.[N].vgw_id
    string    VPN网关ID
  vpn_connections.[N].vgw_ip
    string    VGW IP
  vpn_connections.[N].style
    string    连接模式
    允许范围[POLICY, STATIC, BGP]
    POLICY: 策略模式
    STATIC: 静态路由模式
    BGP: bgp路由模式
  vpn_connections.[N].cgw_id
    string    对端网关ID
  vpn_connections.[N].peer_subnets.[N]
    array<string>    对端网段
  vpn_connections.[N].tunnel_local_address
    string    本端隧道口地址
  vpn_connections.[N].tunnel_peer_address
    string    对端隧道口地址
  vpn_connections.[N].enable_nqa
    boolean    开启NQA检测
  vpn_connections.[N].enable_hub
    boolean    开启分支互联
  vpn_connections.[N].policy_rules.[N].rule_index
    integer    规则ID
  vpn_connections.[N].policy_rules.[N].source
    string    源地址网段
  vpn_connections.[N].policy_rules.[N].destination.[N]
    array<string>    目的地址网段
  vpn_connections.[N].ikepolicy
    string    ike策略对象
  vpn_connections.[N].ikepolicy.ike_version
    string    IKE协商版本
  vpn_connections.[N].ikepolicy.phase1_negotiation_mode
    string    协商模式，ike版本为v1时生效
  vpn_connections.[N].ikepolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connections.[N].ikepolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connections.[N].ikepolicy.dh_group
    string    DH密钥组
  vpn_connections.[N].ikepolicy.authentication_method
    string    ike协商时的认证方法
  vpn_connections.[N].ikepolicy.lifetime_seconds
    integer    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  vpn_connections.[N].ikepolicy.local_id_type
    string    本端ID类型
  vpn_connections.[N].ikepolicy.local_id
    string    本端ID
  vpn_connections.[N].ikepolicy.peer_id_type
    string    对端ID类型
  vpn_connections.[N].ikepolicy.peer_id
    string    对端ID
  vpn_connections.[N].ikepolicy.dpd
    string    对等体存活检测对象
  vpn_connections.[N].ikepolicy.dpd.interval
    integer    对等体存活检测空闲时间
  vpn_connections.[N].ikepolicy.dpd.timeout
    integer    对等体存活检测报文重传间隔
  vpn_connections.[N].ikepolicy.dpd.msg
    string    对等体存活检测报文格式
  vpn_connections.[N].ipsecpolicy
    string    ipsec策略对象
  vpn_connections.[N].ipsecpolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connections.[N].ipsecpolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connections.[N].ipsecpolicy.pfs
    string    PFS使用的DH密钥组
  vpn_connections.[N].ipsecpolicy.transform_protocol
    string    传输模式
  vpn_connections.[N].ipsecpolicy.lifetime_seconds
    integer    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  vpn_connections.[N].ipsecpolicy.encapsulation_mode
    string    封装模式，当前只有tunnel模式
  vpn_connections.[N].created_at
    string    创建时间
  vpn_connections.[N].updated_at
    string    更新时间
  vpn_connections.[N].enterprise_project_id
    string    企业项目ID
  vpn_connections.[N].connection_monitor_id
    string    连接监控ID
  vpn_connections.[N].ha_role
    string    连接的HA角色
  vpn_connections.[N].tags.[N].key
    string    标签的key
  vpn_connections.[N].tags.[N].value
    string    标签的value
  vpn_connections.[N].peer_subnets_v6.[N]
    array<string>    使能ipv6的对端子网
  vpn_connections.[N].policy_rules_v6.[N].rule_index
    integer    规则ID
  vpn_connections.[N].policy_rules_v6.[N].source
    string    源地址网段
  vpn_connections.[N].policy_rules_v6.[N].destination.[N]
    array<string>    目的地址网段
  vpn_connections.[N].bgp_peer
    string    bgp对等体
  vpn_connections.[N].bgp_peer.peer_ip_address
    string    对端IP地址
  vpn_connections.[N].bgp_peer.peer_asn
    integer    对端AS号
  vpn_connections.[N].bgp_peer.state
    string    状态
  vpn_connections.[N].bgp_peer.state_duration
    string    状态周期
  vpn_connections.[N].bgp_peer.num_received_routes
    integer    接收到的路由数量
  vpn_connections.[N].bgp_peer.num_message_received
    integer    接收到的消息数量
  vpn_connections.[N].bgp_peer.num_message_sent
    integer    已发送的消息数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  page_info.current_count
    integer    当前列表中资源数量
  request_id
    string    请求ID
  total_count
    integer    租户下连接总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0,
  "vpn_connections": [
    {
      "bgp_peer": {
        "num_message_received": 0,
        "num_message_sent": 0,
        "num_received_routes": 0,
        "peer_asn": 0,
        "peer_ip_address": "string",
        "state": "string",
        "state_duration": "string"
      },
      "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
      "connection_monitor_id": "string",
      "created_at": "string",
      "enable_hub": true,
      "enable_nqa": true,
      "enterprise_project_id": "string",
      "ha_role": "string",
      "id": "f73b39c6-e64c-4a5d-b71b-a3b7b964f068",
      "ikepolicy": {
        "authentication_algorithm": "sha1",
        "authentication_method": "pre-share",
        "dh_group": "group15",
        "dpd": {
          "interval": 0,
          "msg": "seq-hash-notify",
          "timeout": 0
        },
        "encryption_algorithm": "aes-128",
        "ike_version": "v1",
        "lifetime_seconds": 86400,
        "local_id": "string",
        "local_id_type": "ip",
        "peer_id": "string",
        "peer_id_type": "ip",
        "phase1_negotiation_mode": "main"
      },
      "ipsecpolicy": {
        "authentication_algorithm": "sha1",
        "encapsulation_mode": "tunnel",
        "encryption_algorithm": "3des",
        "lifetime_seconds": 3600,
        "pfs": "string",
        "transform_protocol": "esp"
      },
      "name": "string",
      "peer_subnets": [
        "192.168.52.0/24",
        "192.168.82.0/24"
      ],
      "peer_subnets_v6": [
        "string"
      ],
      "policy_rules": [
        {
          "destination": [
            "string"
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "policy_rules_v6": [
        {
          "destination": [
            "string"
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "status": "PENDING_CREATE",
      "style": "policy",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tunnel_local_address": "169.254.43.1/30",
      "tunnel_peer_address": "169.254.43.2/30",
      "updated_at": "string",
      "vgw_id": "377a58e0-b184-4e92-a2d3-804d9fc73cb4",
      "vgw_ip": "2cc906a2-20a1-490d-9a10-9e9970c470aa"
    }
  ]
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
