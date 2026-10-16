# ListNatGateways

查询公网NAT网关实例列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nat_gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  --created_at
    optional    string    query    公网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  --description
    optional    string    query    公网NAT网关实例的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --enterprise_project_id
    optional    string    query    企业项目ID。创建公网NAT网关实例时，关联的企业项目ID。
  --id
    optional    string    query    公网NAT网关实例的ID。
  --internal_network_id
    optional    string    query    公网NAT网关下行口（DVR的下一跳）所属的network id。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    分页查询的起始资源ID，表示从指定资源的下一条记录开始查询。
    - 若不传入marker和limit参数，查询结果返回第一页全部资源记录（默认2000条）。
    - 若不传入marker参数，limit为10，查询结果返回第1~10条资源记录。
    - 若marker为第10条记录的资源ID，limit为10，查询结果返回第11~20条资源记录。
    - 若marker为第10条记录的资源ID，不传入limit参数，查询结果返回第11条及之后的资源记录（默认2000条）。
  --name
    optional    string    query    公网NAT网关实例的名字，长度限制为64。
    公网NAT网关实例的名字仅支持数字、字母、_（下划线）、-（中划线）、中文
  --router_id
    optional    string    query    VPC的id。
  --sort_dir
    optional    string    query    返回结果按照升序或降序排列，默认降序desc，升序为asc
  --sort_key
    optional    string    query    排序使用的key
  --spec
    optional    array<string>    query    公网NAT网关实例的规格。
    取值为：
    - 1：小型，SNAT最大连接数10000
    - 2：中型，SNAT最大连接数50000
    - 3：大型，SNAT最大连接数200000
    - 4：超大型，SNAT最大连接数1000000
    - 5：企业型，SNAT最大连接数10000000
  --status
    optional    array<string>    query    公网NAT网关实例的状态。
    取值为: 
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - INACTIVE: 不可用
  --tenant_id
    optional    string    query    项目的ID。
```

## 请求示例

1. 执行 `hcloud NAT ListNatGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListNatGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "created_at": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "internal_network_id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "router_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "tenant_id": "value"
  }
}
```

```bash
hcloud NAT ListNatGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nat_gateways.[N].id
    string    公网NAT网关实例的ID。
  nat_gateways.[N].tenant_id
    string    项目的ID。
  nat_gateways.[N].name
    string    公网NAT网关实例的名字，长度限制为64。
  nat_gateways.[N].description
    string    公网NAT网关实例的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  nat_gateways.[N].spec
    string    公网NAT网关的规格。
    取值为：
    - 1：小型，SNAT最大连接数10000
    - 2：中型，SNAT最大连接数50000
    - 3：大型，SNAT最大连接数200000
    - 4：超大型，SNAT最大连接数1000000
    - 5：企业型，SNAT最大连接数10000000
  nat_gateways.[N].status
    string    公网NAT网关实例的状态。
    取值为:  
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - INACTIVE: 不可用
  nat_gateways.[N].admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  nat_gateways.[N].created_at
    string    公网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  nat_gateways.[N].router_id
    string    VPC的id。
  nat_gateways.[N].internal_network_id
    string    公网NAT网关下行口（DVR的下一跳）所属的network id。
  nat_gateways.[N].enterprise_project_id
    string    企业项目ID。
    创建公网NAT网关实例时，关联的企业项目ID。
  nat_gateways.[N].session_conf.tcp_session_expire_time
    integer    TCP会话过期时间。
  nat_gateways.[N].session_conf.udp_session_expire_time
    integer    UDP会话过期时间。
  nat_gateways.[N].session_conf.icmp_session_expire_time
    integer    ICMP会话过期时间。
  nat_gateways.[N].session_conf.tcp_time_wait_time
    integer    TCP连接关闭时TIME_WAIT状态持续时间。
  nat_gateways.[N].ngport_ip_address
    string    公网NAT网关私有IP地址，由VPC中子网分配。
  nat_gateways.[N].billing_info
    string    订单信息。此字段只有在订购包周期资源时才会有订单信息，而在订购按需资源时则为空。
  nat_gateways.[N].dnat_rules_limit
    integer    公网NAT网关下DNAT规则数量限制，默认为200。
  nat_gateways.[N].snat_rule_public_ip_limit
    integer    公网NAT网关下SNAT规则EIP池中EIP数量限制，默认为20。
  nat_gateways.[N].pps_max
    integer    网关每秒能够接收或发送的数据包数量，代表网络设备的流量处理能力。
  nat_gateways.[N].bps_max
    integer    网关每秒能够接收或发送的带宽大小，代表网络设备的流量处理能力。单位M
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nat_gateways": [
    {
      "admin_state_up": true,
      "billing_info": null,
      "created_at": "2017-11-15 14:50:39.505112",
      "description": "nat01",
      "dnat_rules_limit": 200,
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "id": "a253be25-ae7c-4013-978b-3c0785eccd63",
      "internal_network_id": "5930796a-6026-4d8b-8790-6c6bfc9f87e8",
      "name": "wj3",
      "ngport_ip_address": "192.168.0.138",
      "router_id": "b1d81744-5165-48b8-916e-e56626feb88f",
      "session_conf": {
        "icmp_session_expire_time": 10,
        "tcp_session_expire_time": 900,
        "tcp_time_wait_time": 5,
        "udp_session_expire_time": 300
      },
      "snat_rule_public_ip_limit": 20,
      "spec": "2",
      "status": "ACTIVE",
      "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
    },
    {
      "admin_state_up": true,
      "billing_info": null,
      "created_at": "2017-11-17 07:41:07.538062",
      "description": "1234",
      "dnat_rules_limit": 200,
      "enterprise_project_id": "0",
      "id": "e824f1b4-4290-4ebc-8322-cfff370dbd1e",
      "internal_network_id": "fc09463b-4ef8-4c7a-93c8-92d9ca6daf9d",
      "name": "lyl001",
      "ngport_ip_address": "192.168.5.210",
      "router_id": "305dc52f-13dd-429b-a2d4-444a1039ba0b",
      "session_conf": {
        "icmp_session_expire_time": 10,
        "tcp_session_expire_time": 900,
        "tcp_time_wait_time": 5,
        "udp_session_expire_time": 300
      },
      "snat_rule_public_ip_limit": 20,
      "spec": "2",
      "status": "ACTIVE",
      "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
