# BatchDeleteOpsEvaluator

该接口用于通过评估器ID列表批量移除不再使用的评估工具定义，
适用场景：
- 冗余清理：定期移除测试阶段产生的临时评估器或已过时的评价准则，保持评估器仓库的整洁。
- 评价体系更迭：当业务评测标准发生重大调整，需要彻底废弃并清理旧版评估逻辑时使用。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --evaluator_ids.[N]
    optional    array<string>    body    **参数解释：**
    待批量删除的评估器唯一标识符列表。
    **约束限制：**
    数组长度0到10000。
    **取值范围：**
    每个ID为长度不超过 100 字符的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchDeleteOpsEvaluator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsEvaluator --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "evaluator_ids": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts BatchDeleteOpsEvaluator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
