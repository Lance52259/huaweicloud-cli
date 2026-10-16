# DeleteOpsSynthesisTask

该接口用于删除指定的数据集合成任务，通过移除任务记录及其关联的临时数据，实现任务列表清理。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets-synthesis/{{synthesis_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --synthesis_id
    required    string    path    **参数解释：**
    合成任务的唯一标识符（ID），该参数用于在路径中指定特定的合成任务，以便执行查询、停止或删除等操作。
    **约束限制：**
    字符串长度限制为1到64个字符。通常采用标准 UUID格式。
    **取值范围：**
    1-64位字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsSynthesisTask --cli-profile=profileName --synthesis_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
