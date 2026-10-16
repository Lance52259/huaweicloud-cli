# CreateNatGateway

创建公网NAT网关实例。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/nat_gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nat_gateway.internal_network_id
    required    string    body    公网NAT网关下行口（DVR的下一跳）所属的network id。
  --nat_gateway.name
    required    string    body    公网NAT网关实例的名字，长度限制为64。
    公网NAT网关实例的名字仅支持数字、字母、_（下划线）、-（中划线）、中文。
  --nat_gateway.router_id
    required    string    body    VPC的id。
  --nat_gateway.spec
    required    string    body    公网NAT网关的规格。
    取值为：
    - 1：小型，SNAT最大连接数10000
    - 2：中型，SNAT最大连接数50000
    - 3：大型，SNAT最大连接数200000
    - 4：超大型，SNAT最大连接数1000000
    - 5：企业型，SNAT最大连接数10000000
  --nat_gateway.description
    optional    string    body    公网NAT网关实例的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --nat_gateway.enterprise_project_id
    optional    string    body    企业项目ID
    创建公网NAT网关实例时，关联的企业项目ID。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
  --nat_gateway.ngport_ip_address
    optional    string    body    公网NAT网关ng口占用的ip。
  --nat_gateway.prepaid_options.is_auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付;
    true：自动支付
    false：不自动支付。
  --nat_gateway.prepaid_options.is_auto_renew
    optional    boolean    body    是否自动续订；
    true：自动续订
    false：不自动续订
  --nat_gateway.prepaid_options.period_num
    optional    integer    body    订购周期数，取值会随运营策略变化。
    period_type为month时，为[1,9]，
    period_type为year时，为[1,3]
  --nat_gateway.prepaid_options.period_type
    optional    string    body    订购周期类型，当前支持包月和包年:
    - month: 包月
    - year: 包年
  --nat_gateway.session_conf.icmp_session_expire_time
    optional    integer    body    ICMP会话过期时间。
  --nat_gateway.session_conf.tcp_session_expire_time
    optional    integer    body    TCP会话过期时间。
  --nat_gateway.session_conf.tcp_time_wait_time
    optional    integer    body    TCP连接关闭时TIME_WAIT状态持续时间。
  --nat_gateway.session_conf.udp_session_expire_time
    optional    integer    body    UDP会话过期时间。
  --nat_gateway.tags.[N]
    optional    array<string>    body    tags支持类型如: a*b
```

## 请求示例

1. 执行 `hcloud NAT CreateNatGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreateNatGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nat_gateway": {
      "description": "value",
      "enterprise_project_id": "value",
      "internal_network_id": "value",
      "name": "value",
      "ngport_ip_address": "value",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value"
      },
      "router_id": "value",
      "session_conf": {
        "icmp_session_expire_time": 1,
        "tcp_session_expire_time": 1,
        "tcp_time_wait_time": 1,
        "udp_session_expire_time": 1
      },
      "spec": "value",
      "tags": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud NAT CreateNatGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  nat_gateway.id
    string    公网NAT网关实例的ID。
  nat_gateway.tenant_id
    string    项目的ID。
  nat_gateway.name
    string    公网NAT网关实例的名字，长度限制为64。
  nat_gateway.description
    string    公网NAT网关实例的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  nat_gateway.spec
    string    公网NAT网关的规格。
    取值为：
    - 1：小型，SNAT最大连接数10000
    - 2：中型，SNAT最大连接数50000
    - 3：大型，SNAT最大连接数200000
    - 4：超大型，SNAT最大连接数1000000
    - 5：企业型，SNAT最大连接数10000000
  nat_gateway.status
    string    公网NAT网关实例的状态。
    取值为:  
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - INACTIVE: 不可用
  nat_gateway.admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  nat_gateway.created_at
    string    公网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  nat_gateway.router_id
    string    VPC的id。
  nat_gateway.internal_network_id
    string    公网NAT网关下行口（DVR的下一跳）所属的network id。
  nat_gateway.enterprise_project_id
    string    企业项目ID。
    创建公网NAT网关实例时，关联的企业项目ID。
  nat_gateway.session_conf.tcp_session_expire_time
    integer    TCP会话过期时间。
  nat_gateway.session_conf.udp_session_expire_time
    integer    UDP会话过期时间。
  nat_gateway.session_conf.icmp_session_expire_time
    integer    ICMP会话过期时间。
  nat_gateway.session_conf.tcp_time_wait_time
    integer    TCP连接关闭时TIME_WAIT状态持续时间。
  nat_gateway.ngport_ip_address
    string    公网NAT网关私有IP地址，由VPC中子网分配。
  nat_gateway.billing_info
    string    订单信息。此字段只有在订购包周期资源时才会有订单信息，而在订购按需资源时则为空。
  nat_gateway.dnat_rules_limit
    integer    公网NAT网关下DNAT规则数量限制，默认为200。
  nat_gateway.snat_rule_public_ip_limit
    integer    公网NAT网关下SNAT规则EIP池中EIP数量限制，默认为20。
  nat_gateway.pps_max
    integer    网关每秒能够接收或发送的数据包数量，代表网络设备的流量处理能力。
  nat_gateway.bps_max
    integer    网关每秒能够接收或发送的带宽大小，代表网络设备的流量处理能力。单位M
  order_id
    string    订单ID。
  nat_gateway_id
    string    公网NAT网关实例的ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "nat_gateway": {
    "admin_state_up": true,
    "billing_info": null,
    "created_at": "2019-04-22T08:47:13.234512Z",
    "description": "my nat gateway 01",
    "dnat_rules_limit": 200,
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "14338426-6afe-4019-996b-3a9525296e11",
    "internal_network_id": "89d66639-aacb-4929-969d-07080b0f9fd9",
    "name": "nat_001",
    "ngport_ip_address": "192.168.0.138",
    "router_id": "d84f345c-80a1-4fa2-a39c-d0d397c3f09a",
    "session_conf": {
      "icmp_session_expire_time": 10,
      "tcp_session_expire_time": 900,
      "tcp_time_wait_time": 5,
      "udp_session_expire_time": 300
    },
    "snat_rule_public_ip_limit": 20,
    "spec": "1",
    "status": "PENDING_CREATE",
    "tenant_id": "70505c941b9b4dfd82fd351932328a2f"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
