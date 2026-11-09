# CreateVpnConnection

创建VPN连接，连接VPN网关与对端网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vpn-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_connection
    required    string    body    VPN连接对象
  --vpn_connection.cgw_id
    required    string    body    对端网关ID
  --vpn_connection.vgw_id
    required    string    body    VPN网关ID
  --vpn_connection.vgw_ip
    required    string    body    VGW IP
  --vpn_connection.enable_health_check
    optional    boolean    body    开启健康检查
  --vpn_connection.enable_hub
    optional    boolean    body    开启分支互联
  --vpn_connection.enable_nqa
    optional    boolean    body    开启NQA检测
  --vpn_connection.ha_role
    optional    string    body    连接的HA角色
  --vpn_connection.ikepolicy
    optional    string    body    ike策略对象
  --vpn_connection.ikepolicy.authentication_algorithm
    optional    string    body    认证算法，SHA1和MD5安全性较低，请慎用
  --vpn_connection.ikepolicy.authentication_method
    optional    string    body    ike协商时的认证方法
  --vpn_connection.ikepolicy.dh_group
    optional    string    body    DH密钥组
  --vpn_connection.ikepolicy.dpd
    optional    string    body    对等体存活检测对象
  --vpn_connection.ikepolicy.dpd.interval
    optional    integer    body    对等体存活检测空闲时间
  --vpn_connection.ikepolicy.dpd.msg
    optional    string    body    对等体存活检测报文格式
  --vpn_connection.ikepolicy.dpd.timeout
    optional    integer    body    对等体存活检测报文重传间隔
  --vpn_connection.ikepolicy.encryption_algorithm
    optional    string    body    加密算法，3DES安全性较低，请慎用
  --vpn_connection.ikepolicy.ike_version
    optional    string    body    IKE协商版本
  --vpn_connection.ikepolicy.lifetime_seconds
    optional    integer    body    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  --vpn_connection.ikepolicy.local_id
    optional    string    body    本端ID
  --vpn_connection.ikepolicy.local_id_type
    optional    string    body    本端ID类型
  --vpn_connection.ikepolicy.peer_id
    optional    string    body    对端ID
  --vpn_connection.ikepolicy.peer_id_type
    optional    string    body    对端ID类型
  --vpn_connection.ikepolicy.phase1_negotiation_mode
    optional    string    body    协商模式，ike版本为v1时生效
  --vpn_connection.ipsecpolicy
    optional    string    body    ipsec策略对象
  --vpn_connection.ipsecpolicy.authentication_algorithm
    optional    string    body    认证算法，SHA1和MD5安全性较低，请慎用
  --vpn_connection.ipsecpolicy.encapsulation_mode
    optional    string    body    封装模式，当前只有tunnel模式
  --vpn_connection.ipsecpolicy.encryption_algorithm
    optional    string    body    加密算法，3DES安全性较低，请慎用
  --vpn_connection.ipsecpolicy.lifetime_seconds
    optional    integer    body    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  --vpn_connection.ipsecpolicy.pfs
    optional    string    body    PFS使用的DH密钥组
  --vpn_connection.ipsecpolicy.transform_protocol
    optional    string    body    传输模式
  --vpn_connection.name
    optional    string    body    VPN连接名称
  --vpn_connection.peer_subnets.[N]
    optional    array<string>    body    对端子网
  --vpn_connection.peer_subnets_v6.[N]
    optional    array<string>    body    使能ipv6的对端子网
  --vpn_connection.policy_rules.[N].destination.[N]
    optional    array<string>    body    目的地址网段
  --vpn_connection.policy_rules.[N].rule_index
    optional    integer    body    规则ID
  --vpn_connection.policy_rules.[N].source
    optional    string    body    源地址网段
  --vpn_connection.policy_rules_v6.[N].destination.[N]
    optional    array<string>    body    目的地址网段
  --vpn_connection.policy_rules_v6.[N].rule_index
    optional    integer    body    规则ID
  --vpn_connection.policy_rules_v6.[N].source
    optional    string    body    源地址网段
  --vpn_connection.psk
    optional    string    body    预共享密钥，只能包含大写字母、小写字母、数字和特殊字符(~!@#$%^()-_+={ },./:;)且至少包含四种字符的三种
  --vpn_connection.style
    optional    string    body    连接模式
    允许范围[policy, static, bgp]
    policy: 策略模式
    static: 静态路由模式
    bgp: bgp路由模式
  --vpn_connection.tags.[N].key
    optional    string    body    标签的key
  --vpn_connection.tags.[N].value
    optional    string    body    标签的value
  --vpn_connection.tunnel_local_address
    optional    string    body    本端隧道口地址
  --vpn_connection.tunnel_peer_address
    optional    string    body    对端隧道口地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN CreateVpnConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateVpnConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpn_connection": {
      "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
      "enable_health_check": true,
      "enable_hub": true,
      "enable_nqa": true,
      "ha_role": "master",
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
      "name": "vpn-8245",
      "peer_subnets": [
        {}
      ],
      "peer_subnets_v6": [
        {}
      ],
      "policy_rules": [
        {
          "destination": [
            {}
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "policy_rules_v6": [
        {
          "destination": [
            {}
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "psk": "123asd!@#",
      "style": "policy",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tunnel_local_address": "169.254.43.1/30",
      "tunnel_peer_address": "169.254.43.2/30",
      "vgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
      "vgw_ip": "2cc906a2-20a1-490d-9a10-9e9970c470aa"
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
hcloud VPN CreateVpnConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  vpn_connection
    string    VPN连接对象
  vpn_connection.id
    string    VPN连接ID
  vpn_connection.name
    string    VPN连接名称
  vpn_connection.vgw_id
    string    VPN网关ID
  vpn_connection.vgw_ip
    string    VGW IP
  vpn_connection.style
    string    连接模式
    允许范围[POLICY, STATIC, BGP]
    POLICY: 策略模式
    STATIC: 静态路由模式
    BGP: bgp路由模式
  vpn_connection.cgw_id
    string    对端网关ID
  vpn_connection.peer_subnets.[N]
    array<string>    对端网段
  vpn_connection.tunnel_local_address
    string    本端隧道口地址
  vpn_connection.tunnel_peer_address
    string    对端隧道口地址
  vpn_connection.enable_nqa
    boolean    开启NQA检测
  vpn_connection.enable_hub
    boolean    开启分支互联
  vpn_connection.enable_health_check
    boolean    开启健康检查
  vpn_connection.policy_rules.[N].rule_index
    integer    规则ID
  vpn_connection.policy_rules.[N].source
    string    源地址网段
  vpn_connection.policy_rules.[N].destination.[N]
    array<string>    目的地址网段
  vpn_connection.ikepolicy
    string    ike策略对象
  vpn_connection.ikepolicy.ike_version
    string    IKE协商版本
  vpn_connection.ikepolicy.phase1_negotiation_mode
    string    协商模式，ike版本为v1时生效
  vpn_connection.ikepolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connection.ikepolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connection.ikepolicy.dh_group
    string    DH密钥组
  vpn_connection.ikepolicy.authentication_method
    string    ike协商时的认证方法
  vpn_connection.ikepolicy.lifetime_seconds
    integer    表示SA的生存周期，当该生存周期超时后IKE SA将自动更新
  vpn_connection.ikepolicy.local_id_type
    string    本端ID类型
  vpn_connection.ikepolicy.local_id
    string    本端ID
  vpn_connection.ikepolicy.peer_id_type
    string    对端ID类型
  vpn_connection.ikepolicy.peer_id
    string    对端ID
  vpn_connection.ikepolicy.dpd
    string    对等体存活检测对象
  vpn_connection.ikepolicy.dpd.interval
    integer    对等体存活检测空闲时间
  vpn_connection.ikepolicy.dpd.timeout
    integer    对等体存活检测报文重传间隔
  vpn_connection.ikepolicy.dpd.msg
    string    对等体存活检测报文格式
  vpn_connection.ipsecpolicy
    string    ipsec策略对象
  vpn_connection.ipsecpolicy.authentication_algorithm
    string    认证算法，SHA1和MD5安全性较低，请慎用
  vpn_connection.ipsecpolicy.encryption_algorithm
    string    加密算法，3DES安全性较低，请慎用
  vpn_connection.ipsecpolicy.pfs
    string    PFS使用的DH密钥组
  vpn_connection.ipsecpolicy.transform_protocol
    string    传输模式
  vpn_connection.ipsecpolicy.lifetime_seconds
    integer    表示配置IPSec连接建立的隧道以时间为基准的生存周期
  vpn_connection.ipsecpolicy.encapsulation_mode
    string    封装模式，当前只有tunnel模式
  vpn_connection.created_at
    string    创建时间
  vpn_connection.updated_at
    string    更新时间
  vpn_connection.enterprise_project_id
    string    企业项目ID
  vpn_connection.ha_role
    string    连接的HA角色
  vpn_connection.tags.[N].key
    string    标签的key
  vpn_connection.tags.[N].value
    string    标签的value
  vpn_connection.peer_subnets_v6.[N]
    array<string>    使能ipv6的对端子网
  vpn_connection.policy_rules_v6.[N].rule_index
    integer    规则ID
  vpn_connection.policy_rules_v6.[N].source
    string    源地址网段
  vpn_connection.policy_rules_v6.[N].destination.[N]
    array<string>    目的地址网段
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "038814ab-28f4-448c-8fae-01e15cad7025",
  "vpn_connection": {
    "authentication_method": "pre-share",
    "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
    "created_at": "2021-12-22T10:45:45.258+08:00",
    "dpd": {
      "interval": 30,
      "msg": "seq-hash-notify",
      "timeout": 15
    },
    "enable_nqa": true,
    "enterprise_project_id": "0",
    "id": "575efd49-a5ef-4a92-a411-8c531e77ed3d",
    "ikepolicy": {
      "authentication_algorithm": "sha2-256",
      "dh_group": "group15",
      "encryption_algorithm": "aes-128",
      "ike_version": "v2",
      "lifetime": {
        "units": "seconds",
        "value": 86400
      },
      "phase1_negotiation_mode": "main"
    },
    "ipsecpolicy": {
      "authentication_algorithm": "sha2-256",
      "encapsulation_mode": "tunnel",
      "encryption_algorithm": "aes-128",
      "lifetime": {
        "units": "seconds",
        "value": 3600
      },
      "pfs": "group15",
      "transform_protocol": "esp"
    },
    "local_id": "x.x.x.x",
    "local_id_type": "ip",
    "name": "vpn-8245",
    "peer_id": "x.x.x.x",
    "peer_id_type": "ip",
    "peer_subnets": [
      "192.168.9.0/24",
      "192.168.111.0/24"
    ],
    "policy_rules": null,
    "project_id": "065803628080d5e72fcac018766843e4",
    "tunnel_local_address": "169.254.43.1/30",
    "tunnel_peer_address": "169.254.43.2/30",
    "type": "route",
    "updated_at": "2021-12-22T10:45:45.258+08:00",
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
