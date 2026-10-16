# ListTrainingJobTags

查询项目下训练作业标签列表接口用于获取指定项目下所有训练作业已使用的标签集合，按标签key聚合，每个key下包含所有不同的value。
该接口适用于以下场景：当用户需要了解项目下训练作业已使用的所有标签键值对，以便进行标签筛选、资源分类或管理时，可以通过此接口获取标签列表。使用该接口的前提条件是用户具有查看标签的权限。查询操作完成后，平台将返回项目下所有训练作业标签的聚合结果，按key分组，每个key下列出该key出现过的所有不同value。若用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/modelarts-training-job/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：每页返回的标签key数量。
    **约束限制**：不涉及。
    **取值范围**：1 - 1000。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：分页查询的偏移量。
    **约束限制**：不涉及。
    **取值范围**：大于等于0。
    **默认取值**：0。
```

## 请求示例

```bash
hcloud ModelArts ListTrainingJobTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释**：标签key。
    **取值范围**：1-128字符，支持字母、数字、中文及特殊字符（_.:=+-@），不能以_sys_开头。
  tags.[N].values.[N]
    array<string>    **参数解释**：该key下出现过的所有不同value列表，已去重。
    **取值范围**：0-255字符，支持字母、数字、中文及特殊字符（_.:/=+-@）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "111",
      "values": [
        "v2",
        "v3"
      ]
    },
    {
      "key": "k2",
      "values": [
        "v2"
      ]
    },
    {
      "key": "test",
      "values": [
        "1122"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
