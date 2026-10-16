# ImportOpsResults

将条目导入到目标评测集，支持导入到现有评测集或创建新评测集。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_description
    optional    string    body    **参数解释：**
    为新建评测集提供的详细功能或内容描述。
    **约束限制：**
    0-400个字符。
    **取值范围：**
    字符长度0-400，任意描述性文本。
    **默认取值：**
    不涉及。
  --dataset_id
    optional    string    body    **参数解释：**
    目标评测集的唯一标识符。为空时将触发创建新评测集。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    字符长度1-64，已存在的评测集ID。
    **默认取值：**
    不涉及。
  --dataset_name
    optional    string    body    **参数解释：**
    当 dataset_id 为空时，定义新建评测集的名称。
    **约束限制：**
    2-100个字符。
    **取值范围：**
    任意字符串。
    **默认取值：**
    不涉及。
  --ids.[N]
    optional    array<string>    body    **参数解释：**
    单条数据项的唯一标识符。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    合法的ID字符串。
    **默认取值：**
    不涉及。
  --is_published
    optional    boolean    body    **参数解释：**
    是否在导入完成后自动发布为一个正式版本。
    **约束限制：**
    布尔值。
    **取值范围：**
    true(自动发布)，false(存入草稿)。
    **默认取值：**
    false。
  --overwrite
    optional    boolean    body    **参数解释：**
    当目标评测集已存在数据时，是否清空原有数据再执行导入。
    **约束限制：**
    布尔值。
    **取值范围：**
    true(全量覆盖)，false(增量追加)。
    **默认取值：**
    false。
  --schema_mapping.[N].source
    optional    string    body    **参数解释：**
    源任务结果中的原始字段键名。
    **约束限制：**
    1-255个字符。
    **取值范围：**
    合法的字段键。
    **默认取值：**
    不涉及。
  --schema_mapping.[N].target
    optional    string    body    **参数解释：**
    目标评测集定义的字段键名。
    **约束限制：**
    1-255个字符。
    **取值范围：**
    字符长度1-255，目标Schema定义的键。
    **默认取值：**
    不涉及。
  --schema_mapping.[N].type
    optional    string    body    **参数解释：**
    字段的数据类型，确保数据校验准确性。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    1-64个字符，String, Integer 等。
    **默认取值：**
    不涉及。
  --task_id
    optional    string    body    **参数解释：**
    待导入数据所属的源任务ID。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    字符长度1-64，合法的任务ID。
    **默认取值：**
    不涉及。
  --type
    optional    string    body    **参数解释：**
    指定导入来源的任务类型。
    **约束限制：**
    枚举值。
    **取值范围：**
    字符长度1-100，evaluation-task(评测记录)，datasets-synthesis(合成样本)。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ImportOpsResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ImportOpsResults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataset_description": "value",
    "dataset_id": "value",
    "dataset_name": "value",
    "ids": [
      {}
    ],
    "is_published": true,
    "overwrite": true,
    "schema_mapping": [
      {
        "source": "value",
        "target": "value",
        "type": "value"
      }
    ],
    "task_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud AgentArts ImportOpsResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dataset_id
    string    **参数解释：**
    数据导入完成后承载结果的目标评测集ID。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "dataset_id": "3ae5941c-8a14-4928-943f-46c37a820abd"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
