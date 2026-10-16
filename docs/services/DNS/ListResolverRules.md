# ListResolverRules

查询解析器转发规则列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/resolverrules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    optional    string    query    待查询的转发规则的域名。
  --endpoint_id
    optional    string    query    终端节点ID。
  --id
    optional    string    query    转发规则ID。
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --marker
    optional    string    query    **参数解释：**
    分页查询的起始资源ID。
    - 查询第一页时，设置为空。
    - 查询下一页时，设置为上一页最后一条资源的ID。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    待查询的转发规则的名称。
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
```

## 请求示例

1. 执行 `hcloud DNS ListResolverRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListResolverRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DNS ListResolverRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resolver_rules.[N].id
    string    转发规则的ID。
  resolver_rules.[N].name
    string    规则名称。
  resolver_rules.[N].domain_name
    string    域名。
  resolver_rules.[N].endpoint_id
    string    当前规则所属的终端节点ID。
  resolver_rules.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  resolver_rules.[N].rule_type
    string    规则类型。
    预留字段，当前默认为FORWARD。
  resolver_rules.[N].ipaddress_count
    integer    当前规则下的IP地址数量。
  resolver_rules.[N].routers.[N].router_id
    string    关联VPC的ID。
  resolver_rules.[N].routers.[N].router_region
    string    关联VPC所在的region。
  resolver_rules.[N].routers.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  resolver_rules.[N].create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  resolver_rules.[N].update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
  page_info.next_marker
    string    **参数解释：**
    下一页的页面标识。
    **取值范围：**
    不涉及。
  page_info.previous_marker
    string    **参数解释：**
    上一页的页面标识。
    **取值范围：**
    不涉及。
  page_info.current_count
    integer    **参数解释：**
    页面数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "total_count": 33
  },
  "resolver_rules": [
    {
      "create_time": "2020-10-18T12:27:31.448",
      "domain_name": "www.example.com",
      "endpoint_id": "8a36f60a753badb401753bade3400001",
      "id": "8a36f60a753badb401753bade3400002",
      "ipaddress_count": 0,
      "name": "rule-xxx",
      "routers": [
        {
          "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa670",
          "router_region": "NetworkService",
          "status": "ACTIVE"
        },
        {
          "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa671",
          "router_region": "NetworkService",
          "status": "ACTIVE"
        }
      ],
      "rule_type": "FORWARD",
      "status": "ACTIVE",
      "update_time": "2020-10-18T12:27:31.448"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
