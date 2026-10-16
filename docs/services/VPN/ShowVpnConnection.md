# ShowVpnConnection

根据连接ID，查询指定的VPN连接的参数

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_connection_id
    required    string    path    vpn连接ID
```

## 请求示例

```bash
hcloud VPN ShowVpnConnection --cli-profile=profileName --project_id=value --vpn_connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  vpn_connection
    string    VPN连接对象
  vpn_connection.bgp_peer
    string    bgp对等体
  vpn_connection.bgp_peer.num_message_received
    integer    接收到的消息数量
  vpn_connection.bgp_peer.num_message_sent
    integer    已发送的消息数量
  vpn_connection.bgp_peer.num_received_routes
    integer    接收到的路由数量
  vpn_connection.bgp_peer.peer_asn
    integer    对端AS号
  vpn_connection.bgp_peer.peer_ip_address
    string    对端IP地址
  vpn_connection.bgp_peer.state
    string    状态
  vpn_connection.bgp_peer.state_duration
    string    状态周期
  vpn_connection.cgw_id
    string    对端网关ID
  vpn_connection.connection_monitor_id
    string    连接监控ID
  vpn_connection.created_at
    string    创建时间
  vpn_connection.enable_hub
    boolean    开启分支互联
  vpn_connection.enable_nqa
    boolean    开启NQA检测
  vpn_connection.enterprise_project_id
    string    企业项目ID
  vpn_connection.ha_role
    string    连接的HA角色
  vpn_connection.id
    string    VPN连接ID
  vpn_connection.ikepolicy
    string    ike策略对象
  vpn_connection.ikepolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connection.ikepolicy.authentication_method
    string    ike协商时的认证方法
  vpn_connection.ikepolicy.dh_group
    string    DH密钥组
  vpn_connection.ikepolicy.dpd
    string    对等体存活检测对象
  vpn_connection.ikepolicy.dpd.interval
    integer    对等体存活检测空闲时间
  vpn_connection.ikepolicy.dpd.msg
    string    对等体存活检测报文格式
  vpn_connection.ikepolicy.dpd.timeout
    integer    对等体存活检测报文重传间隔
  vpn_connection.ikepolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connection.ikepolicy.ike_version
    string    IKE协商版本
  vpn_connection.ikepolicy.lifetime_seconds
    integer    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  vpn_connection.ikepolicy.local_id
    string    本端ID
  vpn_connection.ikepolicy.local_id_type
    string    本端ID类型
  vpn_connection.ikepolicy.peer_id
    string    对端ID
  vpn_connection.ikepolicy.peer_id_type
    string    对端ID类型
  vpn_connection.ikepolicy.phase1_negotiation_mode
    string    协商模式，ike版本为v1时生效
  vpn_connection.ipsecpolicy
    string    ipsec策略对象
  vpn_connection.ipsecpolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connection.ipsecpolicy.encapsulation_mode
    string    封装模式，当前只有tunnel模式
  vpn_connection.ipsecpolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connection.ipsecpolicy.lifetime_seconds
    integer    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  vpn_connection.ipsecpolicy.pfs
    string    PFS使用的DH密钥组
  vpn_connection.ipsecpolicy.transform_protocol
    string    传输模式
  vpn_connection.name
    string    VPN连接名称
  vpn_connection.peer_subnets
    array    对端网段
  vpn_connection.peer_subnets_v6
    array    使能ipv6的对端子网
  vpn_connection.policy_rules
    array    策略模式的策略规则组
  vpn_connection.policy_rules.destination
    array    目的地址网段
  vpn_connection.policy_rules.rule_index
    integer    规则ID
  vpn_connection.policy_rules.source
    string    源地址网段
  vpn_connection.policy_rules_v6
    array    策略模式的ipv6策略规则组
  vpn_connection.policy_rules_v6.destination
    array    目的地址网段
  vpn_connection.policy_rules_v6.rule_index
    integer    规则ID
  vpn_connection.policy_rules_v6.source
    string    源地址网段
  vpn_connection.status
    string    VPN连接状态
  vpn_connection.style
    string    连接模式
    允许范围[POLICY, STATIC, BGP]
    POLICY: 策略模式
    STATIC: 静态路由模式
    BGP: bgp路由模式
  vpn_connection.tags
    array    标签
  vpn_connection.tags.key
    string    标签的key
  vpn_connection.tags.value
    string    标签的value
  vpn_connection.tunnel_local_address
    string    本端隧道口地址
  vpn_connection.tunnel_peer_address
    string    对端隧道口地址
  vpn_connection.updated_at
    string    更新时间
  vpn_connection.vgw_id
    string    VPN网关ID
  vpn_connection.vgw_ip
    string    VGW IP
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "vpn_connection": {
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
