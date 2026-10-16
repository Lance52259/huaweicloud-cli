# StartNewPipeline

启动流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v3/pipelines/{{pipeline_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pipeline_id
    required    string    path    流水线ID
  --build_params.[N].name
    optional    string    body    **参数解释**：
    构建参数名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --build_params.[N].value
    optional    string    body    **参数解释**：
    构建参数值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过8192个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsPipeline StartNewPipeline --cli-profile=profileName --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  build_id
    string    **参数解释**：
    流水线执行ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  pipeline_id
    string    **参数解释**：
    流水线ID。
    **取值范围**：
    32位字符，由数字和字母组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_id": "11",
  "pipeline_id": "8ea695be977c4556bde87f28bdcc33b3"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
