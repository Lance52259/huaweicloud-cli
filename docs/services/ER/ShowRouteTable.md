# ShowRouteTable

查询路由表详情

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --route_table_id
    required    string    path    路由表ID
```

## 请求示例

```bash
hcloud ER ShowRouteTable --cli-profile=profileName --project_id=value --er_id=value --route_table_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  route_table.id
    string    路由表的id
  route_table.name
    string    路由表名字
  route_table.description
    string    描述信息
  route_table.is_default_association
    boolean    是否为默认关联的路由表
  route_table.is_default_propagation
    boolean    是否为默认传递路由表
  route_table.state
    string    路由表状态，支持的状态有pending | available | deleting | deleted | failed
  route_table.tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  route_table.tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  route_table.created_at
    string    创建时间
  route_table.updated_at
    string    更新时间
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_table": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "rtb-for-a",
    "id": "4ab54142-7c92-48ad-8288-77727a231052",
    "is_default_association": false,
    "is_default_propagation": false,
    "name": "my-route-table",
    "state": "available",
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
