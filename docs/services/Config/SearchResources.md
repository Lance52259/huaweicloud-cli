# SearchResources

Returns a list of Resources

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/resources/search`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --type
    required    string    body    资源类型
  --ep_id.[N]
    optional    array<string>    body    企业项目id列表
  --limit
    optional    integer    body    分页限制
  --marker
    optional    string    body    分页参数
  --name.[N]
    optional    array<string>    body    名称列表
  --project_id.[N]
    optional    array<string>    body    项目id列表
  --properties.[N].field
    optional    string    body    搜索字段
  --properties.[N].value.[N]
    optional    array<string>    body    搜索值列表
  --region_id.[N]
    optional    array<string>    body    区域id列表
  --tags.[N].key
    optional    string    body    标签key
  --tags.[N].value.[N]
    optional    array<string>    body    标签值列表
```

## 请求示例

1. 执行 `hcloud Config SearchResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config SearchResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ep_id": [
      {}
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      {}
    ],
    "project_id": [
      {}
    ],
    "properties": [
      {
        "field": "value",
        "value": [
          {}
        ]
      }
    ],
    "region_id": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": [
          {}
        ]
      }
    ],
    "type": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config SearchResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
  resources
    array    资源列表
  resources.checksum
    string    资源详情校验码
  resources.created
    string    资源创建时间
  resources.ep_id
    string    企业项目id
  resources.ep_name
    string    企业项目名称
  resources.id
    string    资源id
  resources.name
    string    资源名称
  resources.project_id
    string    Openstack中的项目id
  resources.project_name
    string    Openstack中的项目名称
  resources.properties
    object    资源详细属性
  resources.properties.{*}
    object    资源详细属性
  resources.provider
    string    云服务名称
  resources.provisioning_state
    string    资源操作状态
  resources.region_id
    string    区域id
  resources.tags
    object    资源Tag
  resources.tags.{*}
    string    -
  resources.type
    string    资源类型
  resources.updated
    string    资源更新时间
  resources.state
    string    资源状态，保有中（Normal）/已删除(Deleted)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "resources": [
    {
      "checksum": "string",
      "created": "string",
      "ep_id": "string",
      "ep_name": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "project_name": "string",
      "properties": {
        "{*}": {}
      },
      "provider": "string",
      "provisioning_state": "string",
      "region_id": "string",
      "state": "string",
      "tags": {
        "{*}": "string"
      },
      "type": "string",
      "updated": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
