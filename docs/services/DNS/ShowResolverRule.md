# ShowResolverRule

查询解析器转发规则。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/resolverrules/{{resolverrule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resolverrule_id
    required    string    path    转发规则ID。
```

## 请求示例

```bash
hcloud DNS ShowResolverRule --cli-profile=profileName --resolverrule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resolver_rule.id
    string    转发规则的ID，UUID形式的一个资源标识。
  resolver_rule.name
    string    规则名称。
  resolver_rule.domain_name
    string    域名。
  resolver_rule.endpoint_id
    string    当前规则所属的终端节点ID。
  resolver_rule.status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  resolver_rule.rule_type
    string    规则类型。
    预留字段，当前默认为FORWARD。
  resolver_rule.ipaddress_count
    integer    当前规则下的IP地址数量。
  resolver_rule.ipaddresses.[N].ip
    string    IP地址信息。
  resolver_rule.routers.[N].router_id
    string    关联VPC的ID。
  resolver_rule.routers.[N].router_region
    string    关联VPC所在的region。
  resolver_rule.routers.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  resolver_rule.create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  resolver_rule.update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resolver_rule": {
    "create_time": "2020-10-18T12:27:31.448",
    "domain_name": "www.example.com",
    "endpoint_id": "8a36f60a753badb401753bade3400001",
    "id": "8a36f60a753badb401753bade3400002",
    "ipaddress_count": 0,
    "ipaddresses": [
      {
        "ip": "1.1.1.1"
      },
      {
        "ip": "2.2.2.2"
      }
    ],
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
