# UpdateAuthMode

更新授权模式接口用于修改指定资源或功能的授权方式和权限配置信息。该接口适用于以下场景：当系统管理员需要调整资源的访问权限、开发者需要更新授权策略以适应新的业务需求，或安全审计人员需要修改授权配置以符合新的安全规范时，可通过此接口更新授权模式的详细信息。使用该接口的前提条件是用户具有更新权限且目标资源或功能的授权模式已存在。调用成功后，接口将更新目标资源的授权模式，并返回更新后的授权模式信息。若用户无权限访问该接口，或目标资源的授权模式不存在，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/auth-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --mode
    required    string    body    **参数解释**：更新的模式类型。
    **取值范围**：
    - strict：严格模式。
    - loose：非严格模式。
```

## 请求示例

```bash
hcloud ModelArts UpdateAuthMode --cli-profile=profileName --mode=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    **参数解释**：账号domainId。
    **取值范围**：不涉及。
  mode
    string    **参数解释**：授权模式。
    **取值范围**：
    - strict：严格模式。
    - loose：非严格模式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "06024304b180d5090fbac00141b6cae0",
  "mode": "strict"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
