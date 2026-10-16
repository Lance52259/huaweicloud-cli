# UpdateEndpoint

更新终端节点。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/endpoint-groups/{{endpoint_group_id}}/endpoints/{{endpoint_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_group_id
    required    string    path    终端节点组ID。
  --endpoint_id
    required    string    path    终端节点ID。
  --endpoint.weight
    optional    integer    body    终端节点权重。
```

## 请求示例

```bash
hcloud GA UpdateEndpoint --cli-profile=profileName --endpoint_group_id=value --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "health_state": "HEALTHY",
    "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
    "ip_address": "208.182.11.121",
    "resource_id": "08155cd2-5897-49be-933f-eec757fd4010",
    "resource_type": "EIP",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z",
    "weight": 5
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
