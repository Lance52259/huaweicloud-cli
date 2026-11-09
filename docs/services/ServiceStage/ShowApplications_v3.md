# ShowApplications

获取所有应用信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications`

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

执行 `hcloud ServiceStage ShowApplications/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowApplications/v3 --skeleton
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
hcloud ServiceStage ShowApplications/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    应用数量。
  applications.[N].id
    string    应用ID。
  applications.[N].name
    string    应用名称。
  applications.[N].component_count
    integer    组件个数。
  applications.[N].creator
    string    创建人。
  applications.[N].project_id
    string    项目ID。
  applications.[N].enterprise_project_id
    string    企业项目ID。
  applications.[N].create_time
    integer    创建时间。
  applications.[N].update_time
    integer    修改时间。
  applications.[N].description
    string    应用描述。
  applications.[N].labels.[N].key
    string    标签名称。
  applications.[N].labels.[N].value
    string    标签值。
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
