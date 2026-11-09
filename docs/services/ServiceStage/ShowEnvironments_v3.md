# ShowEnvironments

此API用来获取所有已经创建环境。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ShowEnvironments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowEnvironments/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ShowEnvironments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    total number of enviroment
  environments.[N].id
    string    -
  environments.[N].name
    string    -
  environments.[N].description
    string    -
  environments.[N].project_id
    string    -
  environments.[N].enterprise_project_id
    string    -
  environments.[N].vpc_id
    string    -
  environments.[N].creator
    string    -
  environments.[N].create_time
    integer    创建时间。
  environments.[N].update_time
    integer    修改时间。
  environments.[N].deploy_mode
    string    -
  environments.[N].labels.[N].key
    string    -
  environments.[N].labels.[N].value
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
