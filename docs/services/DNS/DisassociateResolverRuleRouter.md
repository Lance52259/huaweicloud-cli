# DisassociateResolverRuleRouter

解析器转发规则解关联VPC。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/resolverrules/{{resolverrule_id}}/disassociaterouter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resolverrule_id
    required    string    path    转发规则ID。
  --router.router_id
    required    string    body    Router(VPC)所属VPC的ID。
```

## 请求示例

```bash
hcloud DNS DisassociateResolverRuleRouter --cli-profile=profileName --resolverrule_id=value --router.router_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  router_id
    string    **参数解释：**
    关联VPC的ID。
    **取值范围：**
    不涉及。
  router_region
    string    **参数解释：**
    关联VPC所在的region。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    关联VPC的状态。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
  "router_region": "xx",
  "status": "PENDING_DELETE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
