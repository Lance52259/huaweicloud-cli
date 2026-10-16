# ListUserWorkflow

获取用户所属空间的流程列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/workflows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_names
    optional    array<string>    query    空间名称列表，多个值之间使用逗号分隔。
  --end_create_time
    optional    integer    query    结束创建时间。
  --end_update_time
    optional    integer    query    结束更新时间。
  --id
    optional    string    query    流程ID，仅支持精确搜索。
  --is_creator
    optional    boolean    query    是否仅展示本人创建资源。
  --labels
    optional    array<string>    query    标签列表。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --name
    optional    string    query    流程名称，支持模糊搜索。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --sort_dir
    optional    string    query    排序规则。
  --sort_key
    optional    string    query    排序规则，默认根据创建时间降序，支持根据create_time|update_time排序。
  --start_create_time
    optional    integer    query    开始创建时间。
  --start_update_time
    optional    integer    query    开始更新时间。
  --summary
    optional    string    query    短描述，支持模糊搜索。
```

## 请求示例

1. 执行 `hcloud eiHealth ListUserWorkflow/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListUserWorkflow/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "eihealth_project_names": [
      "value1"
    ],
    "end_create_time": 1,
    "end_update_time": 1,
    "id": "value",
    "is_creator": true,
    "labels": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_create_time": 1,
    "start_update_time": 1,
    "summary": "value"
  }
}
```

```bash
hcloud eiHealth ListUserWorkflow/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflows.[N].id
    string    流程id
  workflows.[N].name
    string    流程名称
  workflows.[N].eihealth_project_id
    string    **参数解释**：
    流程所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  workflows.[N].eihealth_project_name
    string    **参数解释**：
    流程所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  workflows.[N].version
    string    流程版本
  workflows.[N].summary
    string    简短描述信息
  workflows.[N].description
    string    描述信息
  workflows.[N].labels.[N]
    array<string>    流程标签
  workflows.[N].create_time
    string    创建流程时间
  workflows.[N].update_time
    string    更新流程时间
  workflows.[N].user_name
    string    创建用户名称
  workflows.[N].source_project_name
    string    源项目名称
  workflows.[N].source_resource_id
    string    源资源id
  count
    integer    当前页的流程列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "workflows": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "description": "description",
      "eihealth_project_id": "d57g37ee-831d-4f64-afca-e2fd05f0824d",
      "eihealth_project_name": "demo-project",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "labels": [
        "labelA",
        "labelB"
      ],
      "name": "demo-workflow",
      "summary": "summary",
      "update_time": "2021-01-30T02:53:26Z",
      "user_name": "gwj-test-01",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
