# CreateNatGatewaySnatRule

创建SNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/snat_rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snat_rule.floating_ip_id
    required    string    body    功能说明：弹性公网IP的id，多个弹性公网IP使用逗号分隔。
    取值范围：最大长度4096字节。
    约束：弹性公网IP的id个数不能超过20个。
  --snat_rule.nat_gateway_id
    required    string    body    公网NAT网关实例的ID。
  --snat_rule.cidr
    optional    string    body    cidr，可以是网段或者主机格式，与network_id参数二选一。
    Source_type=0时，cidr必须是vpc 子网网段的子集(不能相等）;
    Source_type=1时，cidr必须指定专线侧网段。
  --snat_rule.description
    optional    string    body    SNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --snat_rule.global_eip_id
    optional    string    body    全域弹性公网IP的id。
  --snat_rule.network_id
    optional    string    body    规则使用的网络id。与cidr参数二选一。
  --snat_rule.source_type
    optional    integer    body    资源类型。
    取值范围：
    - 0：VPC侧，可以指定network_id 或者cidr
    - 1：专线侧，只能指定cidr
    不输入默认为0（VPC）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreateNatGatewaySnatRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreateNatGatewaySnatRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snat_rule": {
      "cidr": "string",
      "description": "snat rule description",
      "floating_ip_id": "string",
      "global_eip_id": "string",
      "nat_gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "network_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "source_type": 0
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
hcloud NAT CreateNatGatewaySnatRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  snat_rule.id
    string    SNAT规则的ID。
  snat_rule.tenant_id
    string    项目的ID。
  snat_rule.nat_gateway_id
    string    公网NAT网关实例的ID。
  snat_rule.cidr
    string    cidr，可以是网段或者主机格式，与network_id参数二选一。
    Source_type=0时，cidr必须是vpc 子网网段的子集(不能相等）;
    Source_type=1时，cidr必须指定专线侧网段。
  snat_rule.source_type
    integer    资源类型。
    取值范围：
    - 0：VPC侧，可以指定network_id 或者cidr
    - 1：专线侧，只能指定cidr
    不输入默认为0（VPC）
  snat_rule.floating_ip_id
    string    功能说明：弹性公网IP的id，多个弹性公网IP使用逗号分隔。
    取值范围：最大长度4096字节。
  snat_rule.description
    string    SNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  snat_rule.status
    string    SNAT规则的状态。
    取值为： 
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
  snat_rule.created_at
    string    SNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  snat_rule.network_id
    string    规则使用的网络id。与cidr参数二选一。
  snat_rule.admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  snat_rule.floating_ip_address
    string    功能说明：弹性公网IP，多个弹性公网IP使用逗号分隔。
  snat_rule.global_eip_id
    string    全域弹性公网IP的id。
  snat_rule.global_eip_address
    string    全域弹性公网IP的地址。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "snat_rule": {
    "admin_state_up": true,
    "cidr": "172.30.0.0/24",
    "created_at": "2017-11-18 07:54:21.665430",
    "description": "",
    "floating_ip_address": "5.21.11.226",
    "floating_ip_id": "bdc10a4c-d81a-41ec-adf7-de857f7c812a",
    "id": "5b95c675-69c2-4656-ba06-58ff72e1d338",
    "nat_gateway_id": "a78fb3eb-1654-4710-8742-3fc49d5f04f8",
    "source_type": 1,
    "status": "PENDING_CREATE",
    "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
