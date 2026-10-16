# DeleteOpsDatasetVersion

该接口用于永久删除指定的评测集历史版本及其关联的所有条目快照数据。
适用场景：
- 合规性清理：根据数据保留政策或合规性要求，物理删除过期的、包含敏感信息的历史数据版本。
- 删除冗余：在评测集生命周期后期，移除冗余的中间过程版本，保持资产列表的整洁。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets/{{dataset_id}}/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --version_id
    required    string    path    **参数解释：**
    待删除的历史版本唯一标识符（ID）。该参数用于在路径中精确定位并移除评测集中特定的历史版本记录。
    **约束限制：**
    固定长度为36字符的 UUID格式。需确保该版本已存在且非当前草稿状态。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsDatasetVersion --cli-profile=profileName --dataset_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
