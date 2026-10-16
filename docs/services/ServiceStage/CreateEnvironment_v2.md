# CreateEnvironment

环境是用于应用部署和运行的计算、存储、网络等基础设施的集合。Servicestage把相同VPC下的CCE集群加上多个ELB、RDS、DCS实例组合为一个环境，如：开发环境，测试环境，预生产环境，生产环境。环境内网络互通，可以按环境维度来管理资源、部署服务，减少具体基础设施运维管理的复杂性。

此API用来创建环境。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cas/environments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --base_resources.[N].id
    required    string    body    资源ID
  --base_resources.[N].type
    required    string    body    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
  --deploy_mode
    required    string    body    -
  --name
    required    string    body    环境名称。
  --vpc_id
    required    string    body    虚拟私有云ID。
  --alias
    optional    string    body    环境别名。
  --base_resources.[N].name
    optional    string    body    资源名称
  --charge_mode
    optional    string    body    收费模式，支持provided、on_demanded、monthly三种模式。
    
    默认provided，表示使用用户提供的已有资源，无需收费。
  --description
    optional    string    body    环境描述。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --optional_resources.[N].id
    optional    string    body    资源ID
  --optional_resources.[N].name
    optional    string    body    资源名称
  --optional_resources.[N].type
    optional    string    body    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
```

## 请求示例

1. 执行 `hcloud ServiceStage CreateEnvironment/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateEnvironment/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alias": "value",
    "base_resources": [
      {
        "id": "value",
        "name": "value",
        "type": "value"
      }
    ],
    "charge_mode": "value",
    "deploy_mode": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "optional_resources": [
      {
        "id": "value",
        "name": "value",
        "type": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage CreateEnvironment/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alias
    string    环境别名。
  base_resources
    array    基础资源。
  base_resources.id
    string    资源ID
  base_resources.name
    string    资源名称
  base_resources.type
    string    -
  charge_mode
    string    收费模式。
  create_time
    integer    创建时间。
  creator
    string    创建人。
  deploy_mode
    string    环境类型
  description
    string    环境描述。
  enterprise_project_id
    string    企业项目ID。
  id
    string    环境ID。
  name
    string    环境名称。
  optional_resources
    array    可选资源。
  optional_resources.id
    string    资源ID
  optional_resources.name
    string    资源名称
  optional_resources.type
    string    -
  project_id
    string    项目ID。
  update_time
    integer    修改时间。
  vpc_id
    string    虚拟私有云ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
