# PublishModel

发布训练任务生成的模型。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/model-train/model/publish`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释**：
    模型名称。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --asset_location
    optional    string    body    **参数解释**：
    模型在OBS存储位置。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-512]个字符。
    **默认取值**：
    不涉及
  --asset_type
    optional    string    body    **参数解释**：
    模型类型。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --asset_version
    optional    string    body    **参数解释**：
    模型版本。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --chat_id
    optional    string    body    **参数解释**：
    对话id。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    模型名称。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-2048]个字符。
    **默认取值**：
    不涉及
  --external_version
    optional    string    body    **参数解释**：
    模型对外显示版本。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --sub_asset_type
    optional    string    body    **参数解释**：
    模型子类型。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --train_job_id
    optional    string    body    **参数解释**：
    训练任务ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse PublishModel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse PublishModel/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_location": "value",
    "asset_type": "value",
    "asset_version": "value",
    "chat_id": "value",
    "description": "value",
    "external_version": "value",
    "name": "value",
    "sub_asset_type": "value",
    "train_job_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OptVerse PublishModel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_id
    string    **参数解释**：
    生成的模型ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "model_id": "model-id-123"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
