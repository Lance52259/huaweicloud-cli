# ListEndpoints

查询终端节点列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --direction
    required    string    query    终端节点方向。
    取值：
    inbound，表示入站终端节点。
    outbound，表示出站终端节点。
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --name
    optional    string    query    终端节点名称。
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
  --vpc_id
    optional    string    query    待查询的终端节点所属VPC的ID。
```

## 请求示例

1. 执行 `hcloud DNS ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "direction": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "vpc_id": "value"
  }
}
```

```bash
hcloud DNS ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoints.[N].id
    string    终端节点的ID，UUID形式的一个资源标识。
  endpoints.[N].name
    string    终端节点的名称。
  endpoints.[N].direction
    string    终端节点方向。
    取值：
    inbound，表示入站终端节点。
    outbound，表示出站终端节点。
  endpoints.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  endpoints.[N].vpc_id
    string    终端节点所属的VPC ID。
  endpoints.[N].ipaddress_count
    integer    该终端节点下的IP地址数量。
  endpoints.[N].resolver_rule_count
    integer    该终端节点下的转发规则数量。
    仅创建出站终端节点时返回该参数。
  endpoints.[N].create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  endpoints.[N].update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "create_time": "2019-03-27T12:25:43.181",
      "direction": "inbound",
      "id": "ff80808169bf16c70169bf1d02270000",
      "ipaddress_count": 6,
      "name": "poi-666",
      "resolver_rule_count": 0,
      "status": "ACTIVE",
      "update_time": "2019-03-27T12:25:43.181",
      "vpc_id": "02443811-acf1-4c22-8f44-e3adf19f6097"
    },
    {
      "create_time": "2019-03-27T08:05:19.916",
      "direction": "inbound",
      "id": "ff80808169be28130169be2e9dc40004",
      "ipaddress_count": 6,
      "name": "poi-667",
      "resolver_rule_count": 0,
      "status": "ERROR",
      "update_time": "2019-03-27T08:05:19.916",
      "vpc_id": "02443811-acf1-4c22-8f44-e3adf19f6097"
    }
  ],
  "metadata": {
    "total_count": 33
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
