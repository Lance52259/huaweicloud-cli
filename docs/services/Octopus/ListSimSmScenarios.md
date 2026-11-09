# ListSimSmScenarios

A DRF ViewSet for Scenario.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/sm/scenarios`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --exclude_group
    optional    integer    query    -
  --file
    optional    string    query    -
  --gen_scenario
    optional    string    query    -
  --group
    optional    array    query    -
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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus ListSimSmScenarios --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimSmScenarios --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "exclude_group": 1,
    "file": "value",
    "gen_scenario": "value",
    "group": [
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus ListSimSmScenarios --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results.[N].url
    string    -
  results.[N].id
    integer    -
  results.[N].created_at
    number    -
  results.[N].updated_at
    number    -
  results.[N].labels.[N].name
    string    标签名称
  results.[N].labels.[N].url
    string    标签地址
  results.[N].labels.[N].id
    integer    标签ID
  results.[N].labels.[N].family
    integer    * `0` - Customized
    * `1` - Odd China
    * `2` - Open Odd
    * `3` - Odd Nhtsa
    * `4` - Open Label
  results.[N].labels.[N].root
    integer    根标签
  results.[N].labels.[N].tag_type
    string    标签类型
  results.[N].labels.[N].parent_names.[N]
    array<string>    父标签名称
  results.[N].gen_scenario
    string    -
  results.[N].road_scenario
    string    -
  results.[N].simulator
    string    仿真器名称,取值范围:A,B,C,D,E
  results.[N].version
    string    版本
  results.[N].filename
    string    -
  results.[N].map_filename
    string    -
  results.[N].model_filename
    string    -
  results.[N].user_id
    string    -
  results.[N].user_name
    string    -
  results.[N].name
    string    -
  results.[N].priority
    integer    * `120` - S
    * `100` - A
    * `80` - B
    * `60` - C
    * `40` - D
  results.[N].status
    integer    * `0` - Released
    * `1` - Available
    * `10` - Initial
    * `11` - Unavailable
    * `12` - Releasing
    * `100` - Deprecated
  results.[N].map
    string    -
  results.[N].model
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
