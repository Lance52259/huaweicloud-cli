# ListModelAssets

获取模型资产列表。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset-manager/model-assets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_actions
    optional    array<string>    query    **参数解释**：
    资产应用场景。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --asset_code
    optional    string    query    **参数解释**：
    资产编码。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --asset_name
    optional    string    query    模型名称，支持模糊匹配
  --asset_source
    optional    string    query    **参数解释**：
    资产来源。
    **约束限制**：
    不涉及
    **取值范围**：
    * Preset：预置
    * AIGallery：订阅
    * Import：导入
    * Publish：发布
    **默认取值**：
    不涉及
  --asset_type
    optional    string    query    **参数解释**：
    资产类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --chat_id
    optional    string    query    **参数解释**：
    对话id。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    返回限制个数。
    **约束限制**：
    不涉及
    **取值范围**：
    [1-1000]
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序规则。
    **约束限制**：
    不涉及
    **取值范围**：
    - DESC：降序。
    - ASC：升序。
    **默认取值**：
    DESC
  --sub_asset_type
    optional    string    query    **参数解释**：
    资产子类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse ListModelAssets/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ListModelAssets/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_actions": [
      "value1"
    ],
    "asset_code": "value",
    "asset_name": "value",
    "asset_source": "value",
    "asset_type": "value",
    "chat_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sub_asset_type": "value"
  }
}
```

```bash
hcloud OptVerse ListModelAssets/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assets.[N].asset_id
    string    **参数解释**：
    资产ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].root_asset_id
    string    **参数解释**：
    根资产ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_name
    string    **参数解释**：
    资产名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_version
    string    **参数解释**：
    资产内部版本。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].external_version
    string    **参数解释**：
    资产对外版本。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].is_available
    string    **参数解释**：
    对外是否可见。
    **约束限制**：
    不涉及
    **取值范围**：
    * 1：可见
    * 0：不可见
    **默认取值**：
    不涉及
  assets.[N].asset_location
    string    **参数解释**：
    OBS存储位置。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_desc
    string    **参数解释**：
    资产描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_type
    string    **参数解释**：
    资产类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].sub_asset_type
    string    **参数解释**：
    资产子类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_code
    string    **参数解释**：
    资产编码。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].asset_source
    string    **参数解释**：
    资产来源。
    **约束限制**：
    不涉及
    **取值范围**：
    * Preset：预置
    * AIGallery：订阅
    * Import：导入
    * Publish：发布
    **默认取值**：
    不涉及
  assets.[N].asset_actions
    string    **参数解释**：
    资产应用场景，多个场景以英文逗号分隔。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].update_time
    integer    **参数解释**：
    更新时间（毫秒时间戳）。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].create_time
    integer    **参数解释**：
    创建时间（毫秒时间戳）。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].creator
    string    **参数解释**：
    模型创建者名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].user_id
    string    **参数解释**：
    模型创建者ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].train_obs_url
    string    **参数解释**：
    生成该模型时用到的数据集。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  count
    integer    **参数解释**：
    资产总数。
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
  "assets": [
    {
      "asset_actions": [
        "QUANTIZATION",
        "EVALUATION"
      ],
      "asset_code": "MODEL_001",
      "asset_id": "asset_id",
      "asset_location": "obs://bucket/path",
      "asset_name": "model_name",
      "asset_source": "Preset",
      "asset_type": "MODEL",
      "asset_version": "v1.0.0",
      "create_time": "2023-12-01T12:00:00Z",
      "creator": "user_name",
      "external_version": "v1.0.0",
      "is_available": true,
      "root_asset_id": "root_asset_id",
      "sub_asset_type": "TRAIN_MODEL",
      "train_obs_url": "obs://bucket/dataset",
      "update_time": "2024-01-01T12:00:00Z",
      "user_id": "user_id"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
