# ShowEnvironments

此API用来获取所有已经创建环境。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/environments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目id
  --environment_id
    optional    string    query    环境id
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --name
    optional    string    query    环境名称
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、name、update_time。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowEnvironments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowEnvironments/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "environment_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ShowEnvironments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    total number of enviroment
  environments
    array    -
  environments.create_time
    integer    创建时间。
  environments.creator
    string    -
  environments.deploy_mode
    string    -
  environments.description
    string    -
  environments.enterprise_project_id
    string    -
  environments.id
    string    -
  environments.labels
    array    -
  environments.labels.key
    string    -
  environments.labels.value
    string    -
  environments.name
    string    -
  environments.project_id
    string    -
  environments.update_time
    integer    修改时间。
  environments.vpc_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "environments": [
    {
      "create_time": 1683339713154,
      "creator": "paas_servicestage_lwx554185",
      "deploy_mode": "virtualmachine",
      "description": "",
      "enterprise_project_id": "0",
      "id": "3fee0e69-97d2-4845-bd5e-c26b497aa69b",
      "labels": [],
      "name": "vdsc",
      "project_id": "sdede***********6969b",
      "update_time": 1683339713154,
      "vpc_id": "081c539d-ed09-43b0-81d7-a87603e528b7"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
