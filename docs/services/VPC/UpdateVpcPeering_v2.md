# UpdateVpcPeering

更新对等连接。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/vpc/peerings/{{peering_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --peering_id
    required    string    path    对等连接ID
  --peering.description
    optional    string    body    功能说明：对等连接描述
    取值范围：0-255个字符，支持数字、字母、中文字符
  --peering.name
    optional    string    body    功能说明：对等连接名称
    取值范围：支持1~64个字符
```

## 请求示例

```bash
hcloud VPC UpdateVpcPeering/v2 --cli-profile=profileName --peering_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "peering": {
    "accept_vpc_info": {
      "tenant_id": "f65e9ebc-ed5d-418b-a931-9a723718ba4e",
      "vpc_id": "f583c072-0bb8-4e19-afb2-afb7c1693be5"
    },
    "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
    "name": "test2",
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
