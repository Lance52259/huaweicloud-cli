# UpdateOpsSynthesisTask

该接口用于对指定的评测集合成任务执行生命周期状态控制，支持触发任务启动或手动中止执行。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/datasets-synthesis/{{synthesis_id}}`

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
  --status
    required    string    body    **参数解释：**
    用户希望任务切换到的目标状态，用于控制任务的启动或紧急停止。
    **约束限制：**
    枚举值。
    **取值范围：**
    running（启动或恢复任务执行，任务将从暂停或初始状态开始运行）、stopped（强制终止任务，任务将立即停止执行并释放资源）。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts UpdateOpsSynthesisTask --cli-profile=profileName --synthesis_id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    操作成功的合成任务唯一标识符。
    **取值范围：**
    系统生成的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"无"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
