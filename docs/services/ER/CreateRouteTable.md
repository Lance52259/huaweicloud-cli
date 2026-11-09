# CreateRouteTable

路由表是企业路由器收发报文的依据，包含了连接的关联关系，传播关系以及路由信息。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --er_id
    required    string    path    企业路由器实例ID
  --route_table.description
    optional    string    body    路由器表描述信息
  --route_table.name
    optional    string    body    路由器表名称
  --route_table.tags.[N].key
    optional    string    body    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --route_table.tags.[N].value
    optional    string    body    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER CreateRouteTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateRouteTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "route_table": {
      "description": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER CreateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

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

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_table": {
    "created_at": "2020-03-11T15:13:31Z",
    "id": "4ab54142-7c92-48ad-8288-77727a231052",
    "is_default_association": false,
    "is_default_propagation": false,
    "name": "my-route-table",
    "state": "pending",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "2020-03-11T15:13:31Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
