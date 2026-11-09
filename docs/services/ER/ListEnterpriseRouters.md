# ListEnterpriseRouters

查询企业路由器列表

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    array    query    企业项目ID
  --id
    optional    array    query    根据资源ID查询，可同时查询多个。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --owned_by_self
    optional    boolean    query    过滤资源是否属于当前租户；取值为true时，只查属于当前租户的资源，不包括共享资源；为false时，查询当前租户及共享给该租户的资源；
  --resource_id
    optional    array    query    连接对应的资源ID列表
  --sort_dir
    optional    array    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key
    optional    array    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state
    optional    array    query    企业路由器实例状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ListEnterpriseRouters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListEnterpriseRouters --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "owned_by_self": true,
    "resource_id": [
      "value1"
    ],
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
hcloud ER ListEnterpriseRouters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    企业路由器实例的ID
  instances.[N].name
    string    企业路由器实例名称
  instances.[N].description
    string    企业路由器实例描述信息
  instances.[N].state
    string    运行状态
  instances.[N].tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  instances.[N].tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  instances.[N].charge_mode
    string    计费模式 按需
  instances.[N].created_at
    string    创建时间
  instances.[N].updated_at
    string    更新时间
  instances.[N].enterprise_project_id
    string    企业项目ID
  instances.[N].project_id
    string    项目ID
  instances.[N].asn
    integer    企业路由器实例的BGP AS号
  instances.[N].enable_default_propagation
    boolean    是否开启默认路由表传播，默认false不开启
  instances.[N].enable_default_association
    boolean    是否开启默认路由表关联，默认false不开启
  instances.[N].default_propagation_route_table_id
    string    默认传播路由表id
  instances.[N].default_association_route_table_id
    string    默认关联路由表id
  instances.[N].availability_zone_ids.[N]
    array<string>    企业路由器所在可用区信息
  instances.[N].auto_accept_shared_attachments
    boolean    是否自动接受共享连接创建，默认false不开启
  instances.[N].domain_id
    string    domain id
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页
  page_info.current_count
    integer    当前列表中资源数量
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "asn": 64512,
      "auto_accept_shared_attachments": false,
      "availability_zone_ids": [
        "az1",
        "az2"
      ],
      "created_at": "2019-09-06 02:11:13Z",
      "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "description": "this is my first enterprise router",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": 0,
      "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
      "name": "my_er",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "updated_at": "2019-09-06 02:11:13Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
