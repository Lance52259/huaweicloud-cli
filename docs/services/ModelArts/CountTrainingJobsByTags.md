# CountTrainingJobsByTags

按标签统计训练作业资源数量接口用于根据标签等条件查询当前项目下符合条件的训练作业总数。
该接口适用于以下场景：当用户需要按标签键值、资源名称等条件统计训练作业数量时，可以通过此接口进行查询。使用该接口的前提条件是用户已登录并具有查看训练作业标签的权限。查询操作完成后，平台将返回符合条件的训练作业总数。若用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/modelarts-training-job/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：返回的数据条目数。
    **约束限制**：不涉及。
    **取值范围**：1 ~ 1000。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从第几条数据开始查询。
    **约束限制**：不涉及。
    **取值范围**：不小于0。
    **默认取值**：0。
  --matches.[N].key
    optional    string    body    **参数解释**：匹配字段名。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --matches.[N].value
    optional    string    body    **参数解释**：匹配值。
    **约束限制**：不涉及。
    **取值范围**：1~255个字符。
    **默认取值**：不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：标签键。
    **约束限制**：不涉及。
    **取值范围**：1~128个字符。
    **默认取值**：不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：标签值列表。
    **约束限制**：最多10个标签值，每个标签值0~255个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释**：是否查询不带任何标签的训练作业。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：false。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts CountTrainingJobsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CountTrainingJobsByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true,
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ModelArts CountTrainingJobsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：符合条件的训练作业总数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "limit should be a num between 1~1000.",
  "error_solution": "Check whether the request parameters are valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
