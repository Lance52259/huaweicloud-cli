# ListEndpoints

查询终端节点组下终端节点列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_group_id
    required    string    path    终端节点组ID。
  --id
    optional    string    query    资源ID。
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --status
    optional    string    query    配置状态，可选范围:
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListEndpoints --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "endpoint_group_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoints.[N].id
    string    终端节点ID。
  endpoints.[N].resource_id
    string    对应后端资源ID。
  endpoints.[N].endpoint_group_id
    string    终端节点组ID。
  endpoints.[N].resource_type
    string    -
  endpoints.[N].resource_type
    string    终端节点类型，取值范围:
    - EIP：本账号中的弹性公网IP
    - ECS：本账号中私网ECS实例
    - ELB：本账号中私网ELB实例
    - CUSTOM_IP：云外公网IP
    - CUSTOM_DOMAIN_NAME：云外公网域名
    - CUSTOM_EIP：本Region的弹性公网IP
  endpoints.[N].status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  endpoints.[N].weight
    integer    终端节点权重。
  endpoints.[N].health_state
    string    终端的健康状态，取值：
    - INITIAL：初始
    - HEALTHY：正常
    - UNHEALTHY：异常
    - NO_MONITOR：未监控
  endpoints.[N].created_at
    string    创建时间。
  endpoints.[N].updated_at
    string    更新时间。
  endpoints.[N].domain_id
    string    租户ID。
  endpoints.[N].ip_address
    string    IP地址。
  endpoints.[N].frozen_info.status
    integer    云服务或资源实例状态，取值：
    - 0：解冻/正常（云服务恢复正常）。
    - 1：冻结（资源和数据会保留，但租户无法再正常使用云服务）。
    - 2：删除/终止（资源和数据将清除）。
  endpoints.[N].frozen_info.effect
    integer    在冻结/解冻操作下，取值：
    - 1（默认值）：冻结可释放。
    - 2：冻结不可释放。
    - 3：冻结后不可续费。
  endpoints.[N].frozen_info.scene.[N]
    array<string>    更新云服务状态的业务场景，取值：
    - ARREAR（默认值）：欠费场景。为正常的运营业务场景，包括包周期资源到期、按需资源扣费失败。
    - POLICE：公安冻结场景。
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页。
  page_info.current_count
    integer    当前列表中资源数量。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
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
      "weight": 10
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
