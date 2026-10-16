# ShowDiagnosisStack

查询stack信息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/diagnosis/stack/{{stack_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --stack_id
    required    string    path    **参数解释**：
    堆ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowDiagnosisStack --cli-profile=profileName --project_id=value --engine=value --stack_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  thread_name
    string    **参数解释**：
    线程名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  stack
    string    **参数解释**：
    客户端的栈信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stack": "xxxxxxxxxxxxxxxx",
  "thread_name": "name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
