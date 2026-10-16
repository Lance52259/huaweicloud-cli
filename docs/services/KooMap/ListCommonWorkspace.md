# ListCommonWorkspace

该接口用于分页查询工作共享空间列表，支持过滤条件：
- 工作共享空间名称（workspace_name）：支持模糊查询。
- 工作共享空间是否置顶显示：最多可置顶4个工作共享空间。
- 创建时间范围（create_time_from和create_time_to）：UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 更新时间范围（update_time_from和update_time_to）：UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- 分页参数：偏移量offset（缺省值为0），每页限制数量limit（缺省值为10）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --create_time_from
    optional    string    query    创建工作共享空间的起始时间。查询在该时间之后创建的工作共享空间。接收UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --create_time_to
    optional    string    query    创建工作共享空间的截止时间。查询在该时间之前创建的工作共享空间。接收UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --limit
    optional    integer    query    分页大小。
  --offset
    optional    integer    query    偏移量。查询时忽略的记录数量。
  --order_by
    optional    string    query    排序字段。置顶空间默认排列在列表最前面，并且根据该排序字段组合排序。
    
    - create_time_asc：按照创建时间升序排列。
    - create_time_desc：按照创建时间降序排列。
  --star
    optional    boolean    query    工作共享空间是否置顶显示（最多可置顶4个）。
    - 0：否
    - 1：是
  --update_time_from
    optional    string    query    更新工作共享空间的起始时间。查询在该时间之后更新的工作共享空间。接收UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --update_time_to
    optional    string    query    更新工作共享空间的截止时间。查询在该时间之前更新的工作共享空间。接收UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --workspace_ids
    optional    array<string>    query    根据工作共享空间ID查询。
  --workspace_name
    optional    string    query    工作共享空间名称。支持模糊查询。
```

## 请求示例

1. 执行 `hcloud KooMap ListCommonWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListCommonWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "create_time_from": "value",
    "create_time_to": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "star": true,
    "update_time_from": "value",
    "update_time_to": "value",
    "workspace_ids": [
      "value1"
    ],
    "workspace_name": "value"
  }
}
```

```bash
hcloud KooMap ListCommonWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].workspace_id
    string    工作共享空间ID。
  data.[N].workspace_name
    string    工作共享空间名称。
  data.[N].workspace_description
    string    工作共享空间描述。
  data.[N].tenant_domain_id
    string    IAM租户账号domain ID。
  data.[N].creator
    string    创建人。
  data.[N].latest_operator
    string    最近修改人。
  data.[N].create_time
    string    创建时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  data.[N].update_time
    string    更新时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  data.[N].star
    integer    工作共享空间是否置顶显示（最多可置顶4个）。
  data.[N].can_delete
    boolean    工作共享空间是否允许删除标志位。当工作共享空间置顶显示或者该空间下存在任务时，取值为“true”，表示不可以删除。
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "can_delete": false,
      "create_time": "2023-05-23T07:57:14Z",
      "creator": "xxxx",
      "latest_operator": "xxxx",
      "star": 0,
      "update_time": "2023-05-23T07:57:14Z",
      "workspace_description": "空间描述",
      "workspace_id": "8c008cabac124f74ad7deba48e1bdf7a",
      "workspace_name": "测试空间1"
    },
    {
      "can_delete": true,
      "create_time": "2023-05-23T07:36:30Z",
      "creator": "xxxx",
      "latest_operator": "xxxx",
      "star": 0,
      "update_time": "2023-05-23T07:36:30Z",
      "workspace_description": "空间描述",
      "workspace_id": "cd8a29375dc0452889e3cce805bace1d",
      "workspace_name": "测试空间2"
    }
  ],
  "page": {
    "limit": 2,
    "offset": 0,
    "total": 12
  }
}
```
### 错误响应示例（HTTP 400）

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

该云服务暂无内置错误码数据。
