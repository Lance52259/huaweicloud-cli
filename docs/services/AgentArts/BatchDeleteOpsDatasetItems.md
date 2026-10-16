# BatchDeleteOpsDatasetItems

该接口用于通过指定条目ID列表，从当前评测集的草稿版本中批量移除特定的数据行，实现对评测集内容的清理。
适用场景：
- 数据清洗：在数据导入后，批量剔除经人工或自动化检测识别出的错误数据、脏数据或重复样本。
- 评测集优化：根据业务需求对现有的评测资源进行精简，移除测试用例。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets/{{dataset_id}}/items`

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
  --item_ids.[N]
    required    array<string>    body    **参数解释：**
    待删除的数据条目唯一标识符列表。
    **约束限制：**
    必填参数；数组长度 1 到 1000。
    **取值范围：**
    符合 MongoDB ObjectID 规范的十六进制字符串列表。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchDeleteOpsDatasetItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsDatasetItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "item_ids": [
      {}
    ]
  },
  "path": {
    "dataset_id": "value"
  }
}
```

```bash
hcloud AgentArts BatchDeleteOpsDatasetItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
