# ShowDataMaskStrategyUserAuth

该API用于获取脱敏策略权限。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-mask-strategy/user-authorization/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    脱敏策略唯一标识。
```

## 请求示例

```bash
hcloud DLI ShowDataMaskStrategyUserAuth --cli-profile=profileName --project_id=value --strategy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  strategy_id
    string    脱敏策略ID。
  users
    array    用户信息。
  users.user_id
    string    用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "strategy_id": "string",
  "users": [
    {
      "user_id": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
