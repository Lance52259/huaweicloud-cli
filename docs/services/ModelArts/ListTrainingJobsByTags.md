# ListTrainingJobsByTags

查询训练作业资源列表接口用于按标签、资源名称等条件筛选项目下符合条件的训练作业资源，并返回每个作业的标签信息。
该接口适用于以下场景：当用户需要通过标签或资源名称筛选训练作业，以进行资源分类管理或批量操作时，可以通过此接口获取符合条件的作业资源列表。使用该接口的前提条件是用户具有查看标签的权限。查询操作完成后，平台将返回符合条件的作业资源列表及总数。若标签格式不合法、标签key重复或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/modelarts-training-job/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：每页返回的资源数量。
    **约束限制**：不涉及。
    **取值范围**：1 - 1000。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：分页查询的偏移量。
    **约束限制**：不涉及。
    **取值范围**：大于等于0。
    **默认取值**：0。
  --matches.[N].key
    optional    string    body    **参数解释**：搜索字段名。
    **取值范围**：resource_name。
  --matches.[N].value
    optional    string    body    **参数解释**：搜索关键词，按资源名称模糊匹配。
    **取值范围**：1-255字符。
  --tags.[N].key
    optional    string    body    **参数解释**：标签key。
    **取值范围**：1-128字符，支持字母、数字、中文及特殊字符（_.:=+-@），不能以_sys_开头。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：该key下的value列表，多个value之间为OR关系。
    **约束限制**：同一key下values不能重复，最多10个。
    **取值范围**：0-255字符，支持字母、数字、中文及特殊字符（_.:/=+-@）。
  --without_any_tag
    optional    boolean    body    **参数解释**：是否查询没有任何标签的作业。
    **约束限制**：设为true时忽略tags筛选条件。
    **取值范围**：
    - true：仅查询无标签的作业
    - false：按tags条件筛选
    **默认取值**：false。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。未创建工作空间时默认值为"0"，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListTrainingJobsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListTrainingJobsByTags --skeleton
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
hcloud ModelArts ListTrainingJobsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_detail
    object    **参数解释**：资源详情，当前为空对象。
    **取值范围**：不涉及。
  resources.[N].workspace_id
    string    **参数解释**：工作空间ID。
    **取值范围**：不涉及。
  resources.[N].resource_id
    string    **参数解释**：训练作业ID。
    **取值范围**：不涉及。
  resources.[N].resource_name
    string    **参数解释**：训练作业名称。
    **取值范围**：不涉及。
  resources.[N].tags.[N].key
    string    **参数解释**：TMS标签的key。
    **取值范围**：不涉及。
  resources.[N].tags.[N].value
    string    **参数解释**：TMS标签的value。
    **取值范围**：不涉及。
  total_count
    integer    **参数解释**：符合条件的训练作业总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "3faf5c03-aaa1-4cbe-879d-24b05d997347",
      "resource_name": "trainjob--py14-108",
      "tags": [
        {
          "key": "test",
          "value": "1122"
        },
        {
          "key": "k2",
          "value": "v2"
        }
      ],
      "workspace_id": "0"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
