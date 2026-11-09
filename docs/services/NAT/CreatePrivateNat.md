# CreatePrivateNat

创建私网NAT网关实例。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat/gateways`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway.downlink_vpcs.[N].virsubnet_id
    required    string    body    私网NAT网关实例所属的子网的ID。
  --gateway.name
    required    string    body    私网NAT网关实例的名字。
    私网NAT网关实例的名字仅支持数字、字母、_（下划线）、-（中划线）、中文。
  --gateway.description
    optional    string    body    私网NAT网关实例的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --gateway.downlink_vpcs.[N].ngport_ip_address
    optional    string    body    私网NAT网关的ngport_ip_addrss。
  --gateway.enterprise_project_id
    optional    string    body    企业项目ID
    创建私网NAT网关实例时，关联的企业项目ID。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
  --gateway.spec
    optional    string    body    私网NAT网关实例的规格。
    取值为：
    - Small：小型
    - Medium：中型
    - Large：大型
    - Extra-large：超大型
    - Extra-xlarge：企业型
  --gateway.tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。
  --gateway.tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreatePrivateNat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreatePrivateNat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "gateway": {
      "description": "private-nat-gateway-description",
      "downlink_vpcs": [
        {
          "ngport_ip_address": "string",
          "virsubnet_id": "53ffacfb-5892-4797-ad3b-4c5bae8e6ca8"
        }
      ],
      "enterprise_project_id": "0",
      "name": "private-nat-gateway-name",
      "spec": "Small",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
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
hcloud NAT CreatePrivateNat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  gateway.id
    string    私网NAT网关实例的ID。
  gateway.project_id
    string    项目的ID。
  gateway.name
    string    私网NAT网关实例的名字。
  gateway.description
    string    私网NAT网关实例的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  gateway.spec
    string    私网NAT网关实例的规格。
    取值为：
    - Small：小型
    - Medium：中型
    - Large：大型
    - Extra-large：超大型
    - Extra-xlarge：企业型
  gateway.status
    string    私网NAT网关实例的状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  gateway.created_at
    string    私网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  gateway.updated_at
    string    私网NAT网关实例的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  gateway.downlink_vpcs.[N].vpc_id
    string    私网NAT网关实例所属VPC的ID。
  gateway.downlink_vpcs.[N].virsubnet_id
    string    私网NAT网关实例所属子网的ID。
  gateway.downlink_vpcs.[N].ngport_ip_address
    string    私网NAT网关的ngport_ip_addrss。
  gateway.tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  gateway.tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  gateway.enterprise_project_id
    string    企业项目ID。
    创建私网NAT网关实例时，关联的企业项目ID。
  gateway.rule_max
    integer    最大规则数。
  gateway.transit_ip_pool_size_max
    integer    中转ip池大小
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "gateway": {
    "created_at": "2019-04-22T08:47:13",
    "description": "private-nat-gateway-description",
    "downlink_vpcs": [
      {
        "ngport_ip_address": "192.168.10.190",
        "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
        "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
      }
    ],
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "id": "14338426-6afe-4019-996b-3a9525296e11",
    "name": "private-nat-gateway-name",
    "project_id": "70505c941b9b4dfd82fd351932328a2f",
    "rule_max": 20,
    "spec": "Small",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "transit_ip_pool_size_max": 1,
    "updated_at": "2019-04-22T08:47:13"
  },
  "request_id": "9882046a9b96f1405472e36d797e33dc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
