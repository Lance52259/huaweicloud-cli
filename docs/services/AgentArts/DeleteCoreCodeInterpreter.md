# DeleteCoreCodeInterpreter

删除指定的代码解释器。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/core/code-interpreters/{{code_interpreter_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --code_interpreter_id
    required    string    path    **参数解释：**
    代码解释器ID，可通过[查询代码解释器列表](https://support.huaweicloud.com/api-agentarts/ListCoreCodeInterpreters.html)接口获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    符合UUID正则^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteCoreCodeInterpreter --cli-profile=profileName --code_interpreter_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.04000401",
  "error_msg": "Authentication failed: invalid token."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": {
    "error_code": "XXX",
    "error_msg": "XXXX"
  },
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.04000403",
  "error_msg": "Authentication failed: you have no permission of XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.04000404",
  "error_msg": "resource xxx not exist"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.04000429",
  "error_msg": "The interface has been limited."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.04000500",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
