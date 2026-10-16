# SwitchStrategy

修改策略状态

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`PUT /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --rule_set_id
    required    string    path    策略ID
  --is_valid
    required    boolean    body    **参数解释**：
    规则模板实例状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开。
    - false：关。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsPipeline SwitchStrategy --cli-profile=profileName --domain_id=value --rule_set_id=value --is_valid=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_set_id": "6cb18ee5ca1c48caa335706e0e5ee288",
  "status": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
