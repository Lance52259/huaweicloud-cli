# CreatePrivateDnat

创建DNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat/dnat-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dnat_rule.gateway_id
    required    string    body    私网NAT网关实例的ID。
  --dnat_rule.transit_ip_id
    required    string    body    中转IP的ID。
  --dnat_rule.description
    optional    string    body    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --dnat_rule.internal_service_port
    optional    string    body    后端实例的端口号。
  --dnat_rule.network_interface_id
    optional    string    body    网络接口ID，支持计算、ELB、VIP等实例的网络接口。
  --dnat_rule.private_ip_address
    optional    string    body    后端实例的私网IP地址。
  --dnat_rule.protocol
    optional    string    body    协议类型。
    目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  --dnat_rule.transit_service_port
    optional    string    body    中转IP的端口号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreatePrivateDnat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreatePrivateDnat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dnat_rule": {
      "description": "dnat rule description",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "internal_service_port": "80",
      "network_interface_id": "dae9393a-b536-491c-a5a2-72edc1104707",
      "private_ip_address": "192.168.1.1",
      "protocol": "tcp",
      "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "transit_service_port": "80"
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
hcloud NAT CreatePrivateDnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  dnat_rule.id
    string    DNAT规则的ID。
  dnat_rule.project_id
    string    项目的ID。
  dnat_rule.description
    string    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  dnat_rule.transit_ip_id
    string    中转IP的ID。
  dnat_rule.gateway_id
    string    私网NAT网关实例的ID。
  dnat_rule.network_interface_id
    string    网络接口ID，支持计算、ELBV2、ELBV3、VIP等实例的端口。
  dnat_rule.type
    string    DNAT规则后端的类型。
    取值：
    - COMPUTE：后端为计算实例。
    - VIP：后端为VIP的实例。
    - ELB：后端为ELBv2的实例。
    - ELBv3：后端为ELBv3的实例。
    - CUSTOMIZE：后端为自定义IP。
  dnat_rule.protocol
    string    协议类型。
    目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  dnat_rule.private_ip_address
    string    后端资源（计算实例、ELBV2、ELBV3、VIP等）的私网IP地址。
  dnat_rule.internal_service_port
    string    后端实例的端口号（计算实例、ELBV2、ELBV3、VIP等)。
  dnat_rule.transit_service_port
    string    中转IP的端口号。
  dnat_rule.enterprise_project_id
    string    企业项目ID。创建DNAT规则时，关联的企业项目ID。
  dnat_rule.created_at
    string    DNAT规则的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  dnat_rule.updated_at
    string    DNAT规则的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  dnat_rule.status
    string    私网NAT的DNAT规则状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "dnat_rule": {
    "created_at": "2019-04-29T07:10:01",
    "description": "aa",
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
    "id": "24dd6bf5-48f2-4915-ad0b-5bb111d39c83",
    "internal_service_port": "0",
    "network_interface_id": "dae9393a-b536-491c-a5a2-72edc1104707",
    "private_ip_address": "192.168.1.72",
    "project_id": "da261828016849188f4dcc2ef94d9da9",
    "protocol": "any",
    "status": "ACTIVE",
    "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
    "transit_service_port": "0",
    "type": "COMPUTE",
    "updated_at": "2019-04-29T07:10:01"
  },
  "request_id": "70505c941b9b4dfd82fd351932328a2f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
