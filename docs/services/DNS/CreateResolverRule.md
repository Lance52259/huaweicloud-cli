# CreateResolverRule

创建解析器转发规则。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/resolverrules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DNS CreateResolverRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateResolverRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_name": "string",
    "endpoint_id": "string",
    "ipaddresses": [
      {
        "ip": "string"
      }
    ],
    "name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DNS CreateResolverRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
