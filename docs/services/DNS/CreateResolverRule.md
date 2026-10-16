# CreateResolverRule

创建解析器转发规则。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/resolverrules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    body    域名。
  --endpoint_id
    required    string    body    当前规则所属的终端节点ID。
  --name
    required    string    body    规则名称。
    取值范围：1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。
  --ipaddresses.[N].ip
    optional    string    body    IP地址。
```

## 请求示例

1. 执行 `hcloud DNS CreateResolverRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateResolverRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_name": "value",
    "endpoint_id": "value",
    "ipaddresses": [
      {
        "ip": "value"
      }
    ],
    "name": "value"
  }
}
```

```bash
hcloud DNS CreateResolverRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  resolver_rule.id
    string    转发规则ID。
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
  resolver_rule.create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  resolver_rule.update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "resolver_rule": {
    "create_time": "2020-10-18T12:27:31.448",
    "domain_name": "www.example.com",
    "endpoint_id": "8a36f60a753badb401753bade3400001",
    "id": "8a36f60a753badb401753bade3400002",
    "ipaddress_count": 2,
    "name": "rule-xxx",
    "rule_type": "FORWARD",
    "status": "ACTIVE",
    "update_time": "2020-10-18T12:27:31.448"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
