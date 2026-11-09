# CreateVpcPeering

创建对等连接。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/vpc/peerings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --peering.accept_vpc_info.vpc_id
    required    string    body    对等连接其中一端vpc ID
  --peering.name
    required    string    body    功能说明：对等连接名称
    取值范围：支持1~64个字符
  --peering.request_vpc_info.vpc_id
    required    string    body    对等连接其中一端vpc ID
  --peering.accept_vpc_info.tenant_id
    optional    string    body    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  --peering.description
    optional    string    body    功能说明：对等连接的描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  --peering.request_vpc_info.tenant_id
    optional    string    body    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC CreateVpcPeering/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateVpcPeering/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "peering": {
      "accept_vpc_info": {
        "tenant_id": "b433fedb577940bfa59abff86482ed1a",
        "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
      },
      "description": "string",
      "name": "peering-01",
      "request_vpc_info": {
        "tenant_id": "b433fedb577940bfa59abff86482ed1a",
        "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
      }
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC CreateVpcPeering/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  peering.id
    string    对等连接ID
  peering.name
    string    功能说明：对等连接名称
    取值范围：支持1~64个字符
  peering.status
    string    功能说明：对等连接状态
    取值范围：
    - PENDING_ACCEPTANCE：等待接受
    - REJECTED：已拒绝。
    - EXPIRED：已过期。
    - DELETED：已删除。
    - ACTIVE：活动的。
  peering.request_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peering.request_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peering.accept_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peering.accept_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peering.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peering.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peering.description
    string    对等连接描述
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "peering": {
    "accept_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "f583c072-0bb8-4e19-afb2-afb7c1693be5"
    },
    "description": "test description",
    "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
    "name": "test",
    "request_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "9daeac7c-a98f-430f-8e38-67f9c044e299"
    },
    "status": "ACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
