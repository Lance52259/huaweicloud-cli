# ListNatGatewayDnatRules

查询DNAT规则列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/dnat_rules`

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
    optional    string    query    DNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  --description
    optional    string    query    DNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --external_service_port
    optional    integer    query    Floatingip对外提供服务的端口号。
    取值范围：0~65535。
  --floating_ip_address
    optional    string    query    弹性公网的IP地址。
  --floating_ip_id
    optional    string    query    弹性公网IP的id。
  --global_eip_address
    optional    string    query    全域弹性公网的IP地址。
  --global_eip_id
    optional    string    query    全域弹性公网IP的id。
  --id
    optional    string    query    DNAT规则的ID。
  --internal_service_port
    optional    integer    query    虚拟机或者裸机对外提供服务的协议端口号。
    取值范围：0~65535。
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
  --nat_gateway_id
    optional    array<string>    query    公网NAT网关实例的ID。
  --port_id
    optional    string    query    虚拟机或者裸机的Port ID，对应虚拟私有云场景，与private_ip参数二选一。
  --private_ip
    optional    string    query    用户私有IP地址，对应专线、云连接场景，与port_id参数二选一。
  --protocol
    optional    array<string>    query    协议类型，目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  --status
    optional    array<string>    query    DNAT规则的状态。
    取值为: 
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
```

## 请求示例

1. 执行 `hcloud NAT ListNatGatewayDnatRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListNatGatewayDnatRules --skeleton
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
    "external_service_port": 1,
    "floating_ip_address": "value",
    "floating_ip_id": "value",
    "global_eip_address": "value",
    "global_eip_id": "value",
    "id": "value",
    "internal_service_port": 1,
    "limit": 1,
    "marker": "value",
    "nat_gateway_id": [
      "value1"
    ],
    "port_id": "value",
    "private_ip": "value",
    "protocol": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListNatGatewayDnatRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dnat_rules.[N].id
    string    DNAT规则的ID。
  dnat_rules.[N].tenant_id
    string    项目的ID。
  dnat_rules.[N].description
    string    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  dnat_rules.[N].port_id
    string    虚拟机或者裸机的Port ID，对应虚拟私有云场景，与private_ip参数二选一。
  dnat_rules.[N].private_ip
    string    用户私有IP地址，对应专线、云连接场景，与port_id参数二选一。
  dnat_rules.[N].internal_service_port
    integer    虚拟机或者裸机对外提供服务的协议端口号。
    取值范围：0~65535。
  dnat_rules.[N].nat_gateway_id
    string    公网NAT网关实例的ID。
  dnat_rules.[N].floating_ip_id
    string    弹性公网IP的id。
  dnat_rules.[N].floating_ip_address
    string    弹性公网IP的IP地址。
  dnat_rules.[N].external_service_port
    integer    Floatingip对外提供服务的端口号。
    取值范围：0~65535。
  dnat_rules.[N].status
    string    DNAT规则的状态。
    取值为：
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
  dnat_rules.[N].admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  dnat_rules.[N].internal_service_port_range
    string    虚拟机或者裸机对外提供服务的协议端口号范围。
    功能说明：该端口范围与external _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围。
  dnat_rules.[N].external_service_port_range
    string    Floatingip对外提供服务的端口号范围。
    功能说明：该端口范围与internal _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围
  dnat_rules.[N].protocol
    string    协议类型，目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  dnat_rules.[N].created_at
    string    DNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  dnat_rules.[N].global_eip_id
    string    全域弹性公网IP的id。
  dnat_rules.[N].global_eip_address
    string    全域弹性公网IP的地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dnat_rules": [
    {
      "admin_state_up": true,
      "created_at": "2017-11-15 15:44:42.595173",
      "description": "my dnat rule 01",
      "external_service_port": 242,
      "floating_ip_address": "5.21.11.226",
      "floating_ip_id": "bf99c679-9f41-4dac-8513-9c9228e713e1",
      "id": "79195d50-0271-41f1-bded-4c089b2502ff",
      "internal_service_port": 993,
      "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
      "port_id": "9a469561-daac-4c94-88f5-39366e5ea193",
      "private_ip": "",
      "protocol": "tcp",
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526d"
    },
    {
      "admin_state_up": true,
      "created_at": "2017-11-16 15:44:42.595173",
      "description": "my dnat rule 01",
      "external_service_port": 0,
      "floating_ip_address": "5.21.11.227",
      "floating_ip_id": "cf99c679-9f41-4dac-8513-9c9228e713e1",
      "id": "89195d50-0271-41f1-bded-4c089b2502ff",
      "internal_service_port": 0,
      "nat_gateway_id": "dda3a125-2406-456c-a11f-598e10578541",
      "port_id": "",
      "private_ip": "192.168.1.100",
      "protocol": "any",
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526d"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
