# ShowApplications

获取所有应用信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、name、update_time。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowApplications/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowApplications/v3 --skeleton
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
    "order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ShowApplications/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applications
    array    应用列表。
  applications.component_count
    integer    组件个数。
  applications.create_time
    integer    创建时间。
  applications.creator
    string    创建人。
  applications.description
    string    应用描述。
  applications.enterprise_project_id
    string    企业项目ID。
  applications.id
    string    应用ID。
  applications.labels
    array    应用标签。
  applications.labels.key
    string    标签名称。
  applications.labels.value
    string    标签值。
  applications.name
    string    应用名称。
  applications.project_id
    string    项目ID。
  applications.update_time
    integer    修改时间。
  count
    integer    应用数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applications": [
    {
      "component_count": 2,
      "create_time": 1571110516233,
      "creator": "demo_user",
      "description": "application_description",
      "enterprise_project_id": "0",
      "id": "14356608-381b-4700-9b2b-0a2f115fd5b7",
      "labels": [
        {
          "key": "application1",
          "value": "value1"
        }
      ],
      "name": "application_name",
      "project_id": "4c5fac143bc3459fae56789ead33a78a",
      "update_time": 1571110516233
    }
  ],
  "count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
