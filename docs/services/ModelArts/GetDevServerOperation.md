# GetDevServerOperation

查询Operation详情接口用于获取指定Operation的详细信息。该接口适用于以下场景：当用户需要了解某个Operation的具体执行情况和状态，以便进行故障排查或操作审计时，可以通过此接口获取相关信息。使用该接口的前提条件是用户已登录并具有查询Operation详情的权限，且指定的Operation已存在。查询操作完成后，接口将返回指定Operation的详细信息，包括Operation ID、操作类型、执行状态、开始时间、结束时间、操作结果等。若用户无权限操作、指定的Operation不存在或Operation ID无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/{{id}}/operation/{{operation_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server实例ID。
    **约束限制**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --operation_id
    required    string    path    **参数解释**：Operation ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts GetDevServerOperation --cli-profile=profileName --project_id=value --id=value --operation_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    **参数解释**：操作ID。
    **取值范围**：长度为[8,36]个字符。
  operation_status
    string    **参数解释**：操作状态。
    **取值范围**：长度为[8,36]个字符。
  operation_type
    string    **参数解释**：操作类型。
    **取值范围**：长度为[8,36]个字符。
  operation_error.code
    string    **参数解释**：错误编码。
    **取值范围**：长度为[8,36]个字符。
  operation_error.message
    string    **参数解释**：错误信息。
    **取值范围**：长度为[2,512]个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "UUID",
  "operation_status": "running",
  "operation_type": "node_detach_volume"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
