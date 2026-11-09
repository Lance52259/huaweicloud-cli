# ListRouteTables

查询路由表列表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --is_default_association_table
    optional    boolean    query    是否为默认关联路由表
  --is_default_propagation_table
    optional    boolean    query    是否为默认传播路由表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --sort_dir
    optional    array    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key
    optional    array    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state
    optional    array    query    状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ListRouteTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListRouteTables --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_default_association_table": true,
    "is_default_propagation_table": true,
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "state": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER ListRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  route_tables.[N].id
    string    路由表的id
  route_tables.[N].name
    string    路由表名字
  route_tables.[N].description
    string    描述信息
  route_tables.[N].is_default_association
    boolean    是否为默认关联的路由表
  route_tables.[N].is_default_propagation
    boolean    是否为默认传递路由表
  route_tables.[N].state
    string    路由表状态，支持的状态有pending | available | deleting | deleted | failed
  route_tables.[N].tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  route_tables.[N].tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  route_tables.[N].created_at
    string    创建时间
  route_tables.[N].updated_at
    string    更新时间
  request_id
    string    请求ID
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页
  page_info.current_count
    integer    当前列表中资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_tables": [
    {
      "description": "rtb-for-a",
      "id": "4ab54142-7c92-48ad-8288-77727a231052",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table1",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    },
    {
      "description": "rtb-for-b",
      "id": "4ab54142-7c92-48ad-8288-77727a231053",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table2",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
