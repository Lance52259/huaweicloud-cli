# BatchCreateNatGatewayDnatRules

批量创建DNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/dnat_rules/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dnat_rules.[N].external_service_port
    required    integer    body    Floatingip对外提供服务的端口号。
    取值范围: 0~65535。
  --dnat_rules.[N].floating_ip_id
    required    string    body    弹性公网IP的id。
  --dnat_rules.[N].internal_service_port
    required    integer    body    虚拟机或者裸机对外提供服务的协议端口号。
    取值范围: 0~65535。
  --dnat_rules.[N].nat_gateway_id
    required    string    body    公网NAT网关实例的ID。
  --dnat_rules.[N].protocol
    required    string    body    协议类型，目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  --dnat_rules.[N].description
    optional    string    body    DNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --dnat_rules.[N].external_service_port_range
    optional    string    body    Floatingip对外提供服务的端口号范围。
    功能说明: 该端口范围与internal _service_port_range按顺序实现1:1映射。
    取值范围: 1~65535。
    约束: 只能以’-’字符连接端口范围。
  --dnat_rules.[N].global_eip_id
    optional    string    body    全域弹性公网IP的id。
  --dnat_rules.[N].internal_service_port_range
    optional    string    body    虚拟机或者裸机对外提供服务的协议端口号范围。
    功能说明: 该端口范围与external _service_port_range按顺序实现1:1映射。
    取值范围: 1~65535。
    约束: 只能以’-’字符连接端口范围。
  --dnat_rules.[N].port_id
    optional    string    body    虚拟机或者裸机的Port ID，对应虚拟私有云场景，与private_ip参数二选一。
  --dnat_rules.[N].private_ip
    optional    string    body    用户私有IP地址，对应专线、云连接场景，与port_id参数二选一。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT BatchCreateNatGatewayDnatRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT BatchCreateNatGatewayDnatRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dnat_rules": [
      {
        "description": "dnat rule description",
        "external_service_port": 0,
        "external_service_port_range": "string",
        "floating_ip_id": "string",
        "global_eip_id": "string",
        "internal_service_port": 0,
        "internal_service_port_range": "string",
        "nat_gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
        "port_id": "string",
        "private_ip": "string",
        "protocol": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud NAT BatchCreateNatGatewayDnatRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "dnat_rules": [
    {
      "admin_state_up": true,
      "created_at": "2019-11-15 15:44:42.595173",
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
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    },
    {
      "admin_state_up": true,
      "created_at": "2019-11-15 15:44:42.595173",
      "description": "my dnat rule 01",
      "external_service_port": 0,
      "floating_ip_address": "5.21.11.227",
      "floating_ip_id": "cf99c679-9f41-4dac-8513-9c9228e713e1",
      "id": "79195d50-0271-41f1-bded-4c089c2502ff",
      "internal_service_port": 0,
      "nat_gateway_id": "dda3a125-2406-456c-a11f-598e10578541",
      "port_id": "",
      "private_ip": "192.168.1.100",
      "protocol": "any",
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
