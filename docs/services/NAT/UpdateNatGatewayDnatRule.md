# UpdateNatGatewayDnatRule

更新指定的DNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/dnat_rules/{{dnat_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dnat_rule_id
    required    string    path    DNAT规则的ID。
  --dnat_rule.nat_gateway_id
    required    string    body    NAT网关的id。
  --dnat_rule.description
    optional    string    body    DNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --dnat_rule.external_service_port
    optional    integer    body    Floatingip对外提供服务的端口号。
    取值范围：0~65535。
  --dnat_rule.external_service_port_range
    optional    string    body    Floatingip对外提供服务的端口号范围。
    功能说明：该端口范围与internal _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围。
  --dnat_rule.floating_ip_id
    optional    string    body    弹性公网IP的id。
  --dnat_rule.global_eip_id
    optional    string    body    全域弹性公网IP的id。
  --dnat_rule.internal_service_port
    optional    integer    body    虚拟机或者裸机对外提供服务的协议端口号。
    取值范围：0~65535。
  --dnat_rule.internal_service_port_range
    optional    string    body    虚拟机或者裸机对外提供服务的协议端口号范围。
    功能说明：该端口范围与external _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围。
  --dnat_rule.port_id
    optional    string    body    虚拟机或者裸机的Port ID，对应虚拟私有云场景，与private_ip参数二选一。
  --dnat_rule.private_ip
    optional    string    body    用户私有IP地址，对应专线、云连接场景，与port_id参数二选一。
  --dnat_rule.protocol
    optional    string    body    协议类型，目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
```

## 请求示例

1. 执行 `hcloud NAT UpdateNatGatewayDnatRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT UpdateNatGatewayDnatRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dnat_rule": {
      "description": "value",
      "external_service_port": 1,
      "external_service_port_range": "value",
      "floating_ip_id": "value",
      "global_eip_id": "value",
      "internal_service_port": 1,
      "internal_service_port_range": "value",
      "nat_gateway_id": "value",
      "port_id": "value",
      "private_ip": "value",
      "protocol": "value"
    }
  },
  "path": {
    "dnat_rule_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud NAT UpdateNatGatewayDnatRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dnat_rule.id
    string    DNAT规则的ID。
  dnat_rule.tenant_id
    string    项目的ID。
  dnat_rule.description
    string    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  dnat_rule.port_id
    string    虚拟机或者裸机的Port ID，对应虚拟私有云场景，与private_ip参数二选一。
  dnat_rule.private_ip
    string    用户私有IP地址，对应专线、云连接场景，与port_id参数二选一。
  dnat_rule.internal_service_port
    integer    虚拟机或者裸机对外提供服务的协议端口号。
    取值范围：0~65535。
  dnat_rule.nat_gateway_id
    string    公网NAT网关实例的ID。
  dnat_rule.floating_ip_id
    string    弹性公网IP的id。
  dnat_rule.floating_ip_address
    string    弹性公网IP的IP地址。
  dnat_rule.external_service_port
    integer    Floatingip对外提供服务的端口号。
    取值范围：0~65535。
  dnat_rule.status
    string    DNAT规则的状态。
    取值为：
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
  dnat_rule.admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  dnat_rule.internal_service_port_range
    string    虚拟机或者裸机对外提供服务的协议端口号范围。
    功能说明：该端口范围与external _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围。
  dnat_rule.external_service_port_range
    string    Floatingip对外提供服务的端口号范围。
    功能说明：该端口范围与internal _service_port_range按顺序实现1:1映射。
    取值范围：1~65535。
    约束：只能以’-’字符连接端口范围
  dnat_rule.protocol
    string    协议类型，目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  dnat_rule.created_at
    string    DNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  dnat_rule.global_eip_id
    string    全域弹性公网IP的id。
  dnat_rule.global_eip_address
    string    全域弹性公网IP的地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dnat_rule": {
    "admin_state_up": true,
    "created_at": "2017-11-15 15:44:42.595173",
    "description": "my dnat rule",
    "external_service_port": 242,
    "floating_ip_address": "5.21.11.226",
    "floating_ip_id": "cf99c679-9f41-4dac-8513-9c9228e713e1",
    "id": "79195d50-0271-41f1-bded-4c089b2502ff",
    "internal_service_port": 993,
    "nat_gateway_id": "a78fb3eb-1654-4710-8742-3fc49d5f04f8",
    "port_id": "9a469561-daac-4c94-88f5-39366e5ea193",
    "protocol": "tcp",
    "status": "ACTIVE",
    "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
