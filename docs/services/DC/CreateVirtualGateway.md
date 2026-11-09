# CreateVirtualGateway

创建虚拟网关

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/virtual-gateways`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virtual_gateway.bgp_asn
    optional    integer    body    虚拟网关本地的BGP自治域号(asn)
  --virtual_gateway.description
    optional    string    body    虚拟网关的描述信息
  --virtual_gateway.enterprise_project_id
    optional    string    body    实例所属企业项目ID
  --virtual_gateway.enterprise_router_id
    optional    string    body    虚拟网关接入的ER的ID，当选择创建接入ER的虚拟网关时必选。
  --virtual_gateway.local_ep_group.[N]
    optional    array<string>    body    虚拟网关到访问云上服务IPv4子网列表，通常是vpc的cidrs[，当选择创建接入VPC的虚拟网关时必选。](tag:dt)
  --virtual_gateway.local_ep_group_ipv6.[N]
    optional    array<string>    body    预留字段用于虚拟网关到访问云上服务IPv6子网列表，通常是vpc的cidrs
  --virtual_gateway.name
    optional    string    body    虚拟网关名字
  --virtual_gateway.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --virtual_gateway.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --virtual_gateway.vpc_id
    optional    string    body    虚拟网关接入的VPC的ID[，当选择创建接入VPC的虚拟网关时必选。](tag:dt)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC CreateVirtualGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateVirtualGateway --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "virtual_gateway": {
      "bgp_asn": 65000,
      "description": "string",
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
      "local_ep_group": [
        {}
      ],
      "local_ep_group_ipv6": [
        {}
      ],
      "name": "vgw-001",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "vpc_id": "d920d76d-a0b7-4453-a39e-22ff55475348"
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
hcloud DC CreateVirtualGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  virtual_gateway.id
    string    虚拟网关的ID
  virtual_gateway.vpc_id
    string    虚拟网关接入的VPC的ID
  virtual_gateway.enterprise_router_id
    string    虚拟网关接入的ER的ID
  virtual_gateway.tenant_id
    string    实例所属项目ID。
  virtual_gateway.name
    string    虚拟网关的名字
  virtual_gateway.description
    string    虚拟网关的描述
  virtual_gateway.type
    string    虚拟网关类型：default
  virtual_gateway.local_ep_group.[N]
    array<string>    虚拟网关到访问云上服务IPv4子网列表，通常是vpc的cidrs
  virtual_gateway.local_ep_group_ipv6.[N]
    array<string>    预留字段用于虚拟网关到访问云上服务IPv6子网列表，通常是vpc的cidrs
  virtual_gateway.admin_state_up
    boolean    管理状态：true或false
  virtual_gateway.status
    string    操作状态，合法值是：ACTIVE，DOWN，BUILD，ERROR，PENDING_CREATE，PENDING_UPDATE，PENDING_DELETE
  virtual_gateway.bgp_asn
    integer    虚拟网关本地的BGP自冶域号(asn)
  virtual_gateway.enterprise_project_id
    string    实例所属企业项目ID
  virtual_gateway.device_id
    string    归属的设备ID
  virtual_gateway.redundant_device_id
    string    归属的冗余设备ID
  virtual_gateway.public_border_group
    string    归属的可用区对应的边界组(public border group)，标识是否homezone局点。
  virtual_gateway.tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  virtual_gateway.tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  request_id
    string    操作请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "string",
  "virtual_gateway": {
    "admin_state_up": true,
    "bgp_asn": 64513,
    "description": "My virtualGateway for prod",
    "device_id": "string",
    "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
    "id": "string",
    "local_ep_group": [
      "192.168.1.0/24"
    ],
    "local_ep_group_ipv6": [
      "string"
    ],
    "name": "vgw-192",
    "public_border_group": "string",
    "redundant_device_id": "string",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "32f7402e18154ce5861c9989df956394",
    "type": "default",
    "vpc_id": "2987769e-5e71-4e23-b69f-6fa1af39dc00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
