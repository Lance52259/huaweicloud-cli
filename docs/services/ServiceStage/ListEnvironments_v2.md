# ListEnvironments

此API用来获取所有已经创建环境。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/environments`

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

1. 执行 `hcloud ServiceStage ListEnvironments/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListEnvironments/v2 --skeleton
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
hcloud ServiceStage ListEnvironments/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    环境总数。
  environments
    array    环境列表。
  environments.alias
    string    环境别名。
  environments.base_resources
    array    基础资源。
  environments.base_resources.id
    string    资源ID
  environments.base_resources.name
    string    资源名称
  environments.base_resources.type
    string    -
  environments.charge_mode
    string    收费模式。
  environments.create_time
    integer    创建时间。
  environments.creator
    string    创建人。
  environments.deploy_mode
    string    环境类型
  environments.description
    string    环境描述。
  environments.enterprise_project_id
    string    企业项目ID。
  environments.id
    string    环境ID。
  environments.name
    string    环境名称。
  environments.optional_resources
    array    可选资源。
  environments.optional_resources.id
    string    资源ID
  environments.optional_resources.name
    string    资源名称
  environments.optional_resources.type
    string    -
  environments.project_id
    string    项目ID。
  environments.update_time
    integer    修改时间。
  environments.vpc_id
    string    虚拟私有云ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "environments": [
    {
      "base_resources": [
        {
          "id": "b6862a62-d916-11e9-bdf1-0255ac101fd9",
          "type": "cce"
        }
      ],
      "charge_mode": "provided",
      "create_time": 1571107531621,
      "deploy_mode": "container",
      "description": "environment_description",
      "enterprise_project_id": "0",
      "id": "345eae98-231e-4a23-92ef-9823c85ce356",
      "name": "environment_name",
      "optional_resources": [
        {
          "id": "default",
          "type": "cse"
        }
      ],
      "project_id": "4c5fac143bc3459fae56789ead33a78a",
      "update_time": 1571107531621,
      "vpc_id": "b9b8f9ad-1a2e-403d-83f1-cb71a3c06df8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
