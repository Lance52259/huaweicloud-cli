# ListTrainingExperiments

查询训练实验列表接口用于获取ModelArts平台上用户已创建的训练实验的列表。
该接口适用于以下场景：当用户需要查看所有或部分训练实验的概要信息，如实验名称、描述、创建时间等时，可以通过此接口查询训练实验列表。使用该接口的前提条件是用户已登录ModelArts平台并具有查看训练实验的权限。查询操作完成后，系统将返回符合条件的训练实验列表。若用户无权限操作或查询条件不合法，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-experiments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回的数据条目数。
  --offset
    optional    integer    query    **参数解释**：分页列表的起始页。
    **约束限制**：最小为0。例如设置为0，则表示从第一页开始查询。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
  --order
    optional    string    query    排序的方式。该字段必须与sort_by同时使用。
    缺省值: desc
    枚举值：
    - asc：表示升序排列，
    - desc：降序排列。
  --sort_by
    optional    string    query    **参数解释**：排序依据字段，例如sort_by=update_time，则表示以条目的更新时间进行排序。
    **约束限制**：不涉及。
    **取值范围**：
    - update_time：更新时间。
    - name：实验名称。
    - create_time：创建时间。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ListTrainingExperiments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListTrainingExperiments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListTrainingExperiments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：查询到所有训练实验总数。
    **取值范围**：不涉及。
  count
    integer    **参数解释**：查询到所有符合查询条件的训练实验总数。
    **取值范围**：不涉及。
  limit
    integer    **参数解释**：查询到所有训练实验限制个数。
    **取值范围**：不涉及。
  offset
    integer    **参数解释**：查询作业的页数，最小为0。例如设置为0，则表示从第一页开始查询。
     **取值范围**：不涉及。
  sort_by
    string    **参数解释**：查询到所有训练实验排序依赖字段。
    **取值范围**：不涉及。
  order
    string    **参数解释**：查询到所有训练实验排序方式。
     **取值范围**： - asc：升序 - desc：降序
  items.[N].metadata.name
    string    **参数解释**：实验名称。
    **取值范围**：不涉及。
  items.[N].metadata.description
    string    **参数解释**：描述信息。
    **取值范围**：不涉及。
  items.[N].metadata.workspace_id
    string    **参数解释**：工作空间ID。
    **取值范围**：不涉及。
  items.[N].metadata.create_time
    integer    **参数解释**：创建时间。
    **取值范围**：不涉及。
  items.[N].metadata.update_time
    integer    **参数解释**：更新时间。
    **取值范围**：不涉及。
  items.[N].metadata.id
    string    **参数解释**：实验ID。
    **取值范围**：不涉及。
  items.[N].statistic.job_count
    integer    **参数解释**：当前实验下的训练作业总个数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "metadata": {
        "create_time": 1749718901720,
        "description": "创建训练作业时新建实验分组",
        "id": "8f583924-3e69-46f0-a18a-12de68d99295",
        "name": "autotest_experimen_w0v04g",
        "update_time": 1749718902000,
        "workspace_id": "0"
      },
      "statistic": {
        "job_count": 0
      }
    },
    {
      "metadata": {
        "create_time": 1749718899517,
        "description": "查询作业实验列表",
        "id": "a2b141a8-7f76-497b-ae82-e8510c4a0168",
        "name": "autotest_experimen_121643",
        "update_time": 1749718899000,
        "workspace_id": "0"
      },
      "statistic": {
        "job_count": 1
      }
    }
  ],
  "limit": 50,
  "offset": 0,
  "order": "desc",
  "sort_by": "update_time",
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
