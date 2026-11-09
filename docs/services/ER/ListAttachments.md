# ListAttachments

查询企业路由器实例下的连接列表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_id
    optional    array    query    连接对应的资源ID列表
  --resource_type
    optional    array    query    - vpc：虚拟私有云
    - vpn：vpn网关
    - vgw：云专线的虚拟网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
  --sort_dir
    optional    array    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key
    optional    array    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state
    optional    array    query    连接状态:pending|available|modifying|deleting|deleted|failed|pending_acceptance|rejected|initiating_request
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER ListAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListAttachments --skeleton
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
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_id": [
      "value1"
    ],
    "resource_type": [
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
hcloud ER ListAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachments.[N].id
    string    连接ID
  attachments.[N].name
    string    连接名字
  attachments.[N].description
    string    描述信息
  attachments.[N].state
    string    连接状态:pending|available|modifying|deleting|deleted|failed|pending_acceptance|rejected|initiating_request|freezed
  attachments.[N].created_at
    string    创建时间
  attachments.[N].updated_at
    string    更新时间
  attachments.[N].tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  attachments.[N].tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  attachments.[N].project_id
    string    项目ID
  attachments.[N].er_id
    string    er id
  attachments.[N].resource_id
    string    内部连接关联的资源ID
  attachments.[N].resource_type
    string    内部连接关联的资源类型:
    - vgw：云专线的虚拟网关
    - vpn：vpn网关
    - 
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
    - vpc：虚拟私有云
    -
  attachments.[N].resource_project_id
    string    资源所属项目ID
  attachments.[N].associated
    boolean    表示此连接是否被关联
  attachments.[N].route_table_id
    string    关联路由表id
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
  "attachments": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "vpc attachment",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "name": "vpc-001",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    },
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "for test",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686403",
      "name": "vpc-002",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "4b8567f6-358f-4a7f-8cd3-3cbb82c0b25f",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "b715e131-3371-4e17-a2de-4f669e24439a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
