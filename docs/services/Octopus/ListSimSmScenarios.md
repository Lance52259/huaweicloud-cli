# ListSimSmScenarios

A DRF ViewSet for Scenario.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/sm/scenarios`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --exclude_group
    optional    integer    query    -
  --file
    optional    string    query    -
  --gen_scenario
    optional    string    query    -
  --group.[N]
    optional    array<integer>    query    -
  --id
    optional    integer    query    -
  --label
    optional    number    query    label
  --limit
    optional    integer    query    Number of results to return per page.
  --map
    optional    integer    query    -
  --name
    optional    string    query    -
  --offset
    optional    integer    query    A page number within the paginated result set.
  --ordering
    optional    string    query    Which field to use when ordering the results.
  --search
    optional    string    query    A search term.
  --simulator
    optional    string    query    仿真器名称,取值范围:A,B,C,D,E
  --source
    optional    string    query    Choices: generalization, road, upload
  --status
    optional    integer    query    * `0` - Released
    * `1` - Available
    * `10` - Initial
    * `11` - Unavailable
    * `12` - Releasing
    * `100` - Deprecated
  --user_name
    optional    string    query    -
  --version
    optional    string    query    * `vtd` - vtd
    * `v0.9.1` - v0.9.1
    * `v1.0.0` - v1.0.0
    * `v1.1.0` - v1.1.0
    * `v1.1.1` - v1.1.1
```

## 请求示例

1. 执行 `hcloud Octopus ListSimSmScenarios --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimSmScenarios --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "exclude_group": 1,
    "file": "value",
    "gen_scenario": "value",
    "group.[N]": [
      "value1"
    ],
    "id": 1,
    "label": 1,
    "limit": 1,
    "map": 1,
    "name": "value",
    "offset": 1,
    "ordering": "value",
    "search": "value",
    "simulator": "value",
    "source": "value",
    "status": 1,
    "user_name": "value",
    "version": "value"
  }
}
```

```bash
hcloud Octopus ListSimSmScenarios --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results
    array    -
  results.created_at
    number    -
  results.filename
    string    -
  results.gen_scenario
    string    -
  results.id
    integer    -
  results.labels
    array    -
  results.labels.family
    string    -
  results.labels.id
    integer    标签ID
  results.labels.name
    string    标签名称
  results.labels.parent_names
    array    父标签名称
  results.labels.root
    integer    根标签
  results.labels.tag_type
    string    标签类型
  results.labels.url
    string    标签地址
  results.map
    string    -
  results.map_filename
    string    -
  results.model
    string    -
  results.model_filename
    string    -
  results.name
    string    -
  results.priority
    string    -
  results.road_scenario
    string    -
  results.simulator
    string    仿真器名称,取值范围:A,B,C,D,E
  results.status
    string    -
  results.updated_at
    number    -
  results.url
    string    -
  results.user_id
    string    -
  results.user_name
    string    -
  results.version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 123,
  "next": "http://api.example.org/accounts/?page=4",
  "previous": "http://api.example.org/accounts/?page=2",
  "results": [
    {
      "created_at": 0,
      "filename": "string",
      "gen_scenario": "string",
      "id": 0,
      "labels": [
        {
          "family": 0,
          "id": 0,
          "name": "string",
          "parent_names": [
            "string"
          ],
          "root": 0,
          "tag_type": "string",
          "url": "string"
        }
      ],
      "map": "string",
      "map_filename": "string",
      "model": "string",
      "model_filename": "string",
      "name": "string",
      "priority": 120,
      "road_scenario": "string",
      "simulator": "string",
      "status": 0,
      "updated_at": 0,
      "url": "string",
      "user_id": "string",
      "user_name": "string",
      "version": "vtd"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
