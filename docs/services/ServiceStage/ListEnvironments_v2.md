# ListEnvironments

此API用来获取所有已经创建环境。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ListEnvironments/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListEnvironments/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ListEnvironments/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    环境总数。
  environments.[N].id
    string    环境ID。
  environments.[N].name
    string    环境名称。
  environments.[N].alias
    string    环境别名。
  environments.[N].description
    string    环境描述。
  environments.[N].project_id
    string    项目ID。
  environments.[N].enterprise_project_id
    string    企业项目ID。
  environments.[N].charge_mode
    string    收费模式。
  environments.[N].deploy_mode
    string    环境类型
  environments.[N].vpc_id
    string    虚拟私有云ID。
  environments.[N].base_resources.[N].id
    string    资源ID
  environments.[N].base_resources.[N].name
    string    资源名称
  environments.[N].base_resources.[N].type
    string    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
  environments.[N].optional_resources.[N].id
    string    资源ID
  environments.[N].optional_resources.[N].name
    string    资源名称
  environments.[N].optional_resources.[N].type
    string    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
  environments.[N].creator
    string    创建人。
  environments.[N].create_time
    integer    创建时间。
  environments.[N].update_time
    integer    修改时间。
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
