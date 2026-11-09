# CreateTransitSubnet

创建中转子网。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat/transit-subnets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --transit_subnet.name
    required    string    body    中转子网的名字。仅支持数字、字母、_（下划线）、-（中划线）、中文。
  --transit_subnet.virsubnet_id
    required    string    body    中转子网的子网ID。
  --transit_subnet.virsubnet_project_id
    required    string    body    中转子网的子网所属的项目ID。仅支持数字和小写字母。
  --transit_subnet.description
    optional    string    body    中转子网的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --transit_subnet.tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。key不能为空。
  --transit_subnet.tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreateTransitSubnet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreateTransitSubnet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "transit_subnet": {
      "description": "transit-subnet-description",
      "name": "transit-subnet_t1",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810"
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
hcloud NAT CreateTransitSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  transit_subnet.id
    string    中转子网的ID
  transit_subnet.name
    string    中转子网的名称
  transit_subnet.description
    string    中转子网的描述
  transit_subnet.virsubnet_project_id
    string    中转子网的子网所属的项目ID
  transit_subnet.project_id
    string    项目ID
  transit_subnet.vpc_id
    string    中转子网的子网所属VPC的ID
  transit_subnet.virsubnet_id
    string    中转子网的子网ID
  transit_subnet.cidr
    string    中转子网的子网网段
  transit_subnet.type
    string    中转子网类型。取值范围：VPC
  transit_subnet.status
    string    中转子网状态。
    取值范围：
    - ACTIVE： 当前资源状态正常。
    - INACTIVE： 不可用。
  transit_subnet.ip_count
    integer    当前中转子网下已分配的中转子网IP数量。
  transit_subnet.created_at
    string    中转子网创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  transit_subnet.updated_at
    string    中转子网更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  transit_subnet.tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  transit_subnet.tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "9882046a9b96f1405472e36d797e33dc",
  "transit_subnet": {
    "cidr": "192.168.1.0/24",
    "created_at": "2021-07-01T09:15:54Z",
    "description": "transit-subnet-description",
    "id": "48b55781-306c-4a90-9cc0-d376337fae4f",
    "ip_count": 0,
    "name": "transit-subnet_t1",
    "project_id": "aea5011c0bc2454d8645a560345da810",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "type": "VPC",
    "updated_at": "2021-04-01T09:15:54Z",
    "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
    "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
