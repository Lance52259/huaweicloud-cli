# ListVpcPeeringInfos

当您的对等连接创建成功后，您可以通过该接口查询所有对等连接信息，包括对等连接的名称、两端vpc的信息等

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/vpc/peering-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    optional    array<string>    query    **参数解释**：
    对等连接的资源ID，填写后按照ID进行过滤，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    每页返回的资源个数。
    **取值范围**：
    0~2000。
  --marker
    optional    string    query    **参数解释**：
    分页查询起始的资源ID，为空时查询第一页。
    **取值范围**：
    对等连接的资源ID。
  --name
    optional    array<string>    query    **参数解释**：
    对等连接的名称，填写后按照名称进行过滤，支持传入多个名称过滤。
    **取值范围**：
    不涉及。
  --status
    optional    string    query    **参数解释**：
    对等连接的状态，填写后按照状态进行过滤。
    **取值范围**：
    - PENDING_ACCEPTANCE：等待接受
    - REJECTED：已拒绝。
    - EXPIRED：已过期。
    - DELETED：已删除。
    - ACTIVE：生效的。
  --tenant_id
    optional    string    query    **参数解释**：
    对等连接的项目ID，填写后按照项目ID进行过滤。
    **取值范围**：
    不涉及。
  --vpc_id
    optional    array<string>    query    **参数解释**：
    对等连接两端的VPC ID，填写后按照VPC ID进行过滤，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC ListVpcPeeringInfos/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListVpcPeeringInfos/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "status": "value",
    "tenant_id": "value",
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC ListVpcPeeringInfos/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  peering_infos.[N].id
    string    对等连接ID
  peering_infos.[N].name
    string    功能说明：对等连接名称
    取值范围：支持1~64个字符
  peering_infos.[N].status
    string    功能说明：对等连接状态
    取值范围：
    - PENDING_ACCEPTANCE：等待接受
    - REJECTED：已拒绝。
    - EXPIRED：已过期。
    - DELETED：已删除。
    - ACTIVE：活动的。
  peering_infos.[N].request_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peering_infos.[N].request_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peering_infos.[N].accept_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peering_infos.[N].accept_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peering_infos.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peering_infos.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peering_infos.[N].description
    string    对等连接描述
  peering_infos_links.[N].href
    string    API链接
  peering_infos_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"peering_infos\": [\n    {\n      \"id\": \"195e6366-39b7-42ec-b7ce-4c8102bdfafd\",\n      \"name\": \"peering-81cf\",\n      \"status\": \"ACTIVE\",\n      \"description\": \"\",\n      \"request_vpc_info\": {\n        \"name\": \"vpc-1\",\n        \"vpc_id\": \"b2e0f0be-7454-48cf-a833-f46fe224b254\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"accept_vpc_info\": {\n        \"name\": \"vpc-2\",\n        \"vpc_id\": \"b61c74a1-aa59-4316-87d7-6366f7b48872\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"created_at\": 2019-11-22T03:56:14.000+00:00,\n      \"updated_at\": 2019-11-22T03:56:14.000+00:00,\n      \"total\": 2\n    },\n    {\n      \"id\": \"3049c814-1e39-4a74-a263-375c6fb1c12d\",\n      \"name\": \"peering-28ae\",\n      \"status\": \"ACTIVE\",\n      \"description\": \"\",\n      \"request_vpc_info\": {\n        \"name\": \"vpc-3\",\n        \"vpc_id\": \"db28e2f1-85c8-4135-a568-cb47e290d70e\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"accept_vpc_info\": {\n        \"name\": \"vpc-4\",\n        \"vpc_id\": \"b61c74a1-aa59-4316-87d7-6366f7b48872\",\n        \"tenant_id\": \"060576782980d5762f9ec014dd2f1148\"\n      },\n      \"created_at\": 2019-11-18T07:02:08.000+00:00,\n      \"updated_at\": 2019-11-18T07:02:08.000+00:00,\n      \"total\": 2\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
