# ListReal3DRefineProducts

查询实景三维精修后处理成果的数据列表。支持的过滤参数：

- refine_product_id：精修后处理成果数据ID。
- task_name：原始实景三维建模任务名称。
- subtask_name：精修后处理任务别名。
- subtask_create_time_from：精修后处理任务创建起始时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- subtask_create_time_to：精修后处理任务创建截止时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- subtask_completed_time_from：精修后处理任务完成起始时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- subtask_completed_time_to：精修后处理任务完成截止时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
- offset：分页参数，偏移量，缺省值为0。
- limit：分页参数，每页数量，缺省值为10。
- order_by：排序参数，支持task_name_asc（原始任务名称增序）、task_name_desc（原始任务名称降序）、subtask_name_asc（后处理任务别名增序）、subtask_name_desc（后处理任务别名降序）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/refineproducts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页大小。
  --offset
    optional    integer    query    偏移量。
  --order_by
    optional    string    query    排序参数，支持task_name_asc（原始实景三维建模任务名称增序）、task_name_desc（原始实景三维建模任务名称降序）、subtask_name_asc（精修后处理任务别名增序）、subtask_name_desc（精修后处理任务别名降序）。
  --refine_product_id
    optional    string    query    精修后处理成果数据ID。
  --subtask_completed_time_from
    optional    string    query    精修后处理任务完成起始时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --subtask_completed_time_to
    optional    string    query    精修后处理任务完成截止时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --subtask_create_time_from
    optional    string    query    精修后处理任务创建起始时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --subtask_create_time_to
    optional    string    query    精修后处理任务创建截止时间，为UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  --subtask_name
    optional    string    query    精修后处理任务别名。
  --task_name
    optional    string    query    原始实景三维建模任务名称。
```

## 请求示例

1. 执行 `hcloud KooMap ListReal3DRefineProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListReal3DRefineProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "refine_product_id": "value",
    "subtask_completed_time_from": "value",
    "subtask_completed_time_to": "value",
    "subtask_create_time_from": "value",
    "subtask_create_time_to": "value",
    "subtask_name": "value",
    "task_name": "value"
  }
}
```

```bash
hcloud KooMap ListReal3DRefineProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  refine_products.[N].id
    string    精修后处理成果数据ID。
  refine_products.[N].name
    string    精修后处理成果数据名称。
  refine_products.[N].status
    string    精修后处理成果数据状态。
    
    - preparing：准备中。处于该状态表示成果数据正在准备，需要在该状态后才能下载、删除。
    - available: 可用。处于该状态时成果数据可以下载、删除。
    - deleting：删除中。成果数据正在删除。
  refine_products.[N].subtask_info.subtask_name
    string    精修后处理任务别名。
  refine_products.[N].subtask_info.subtask_id
    string    精修后处理任务ID。
  refine_products.[N].subtask_info.create_time
    string    精修后处理任务创建时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].subtask_info.completed_time
    string    精修后处理任务完成时间。格式为UTC时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].task_info.task_id
    string    原始实景三维建模任务ID。
  refine_products.[N].task_info.task_name
    string    原始实景三维建模任务名称。
  refine_products.[N].task_info.workspace_id
    string    关联工作共享空间ID。
  refine_products.[N].task_info.task_params
    string    原始实景三维建模任务参数。
  refine_products.[N].task_info.task_exec_start_time
    string    原始实景三维建模任务执行开始时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].task_info.task_exec_end_time
    string    原始实景三维建模任务执行结束时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].product_details.[N].type
    string    文件类型。nerf_osgb: 输出三维预览OSGB文件。
  refine_products.[N].product_details.[N].storage_size_byte
    number    文件占用存储空间大小（字节）。
  refine_products.[N].product_details.[N].files.[N]
    array<string>    文件列表。
  refine_products.[N].storage_size_byte
    number    精修后处理成果数据占用存储空间大小（字节）。
  refine_products.[N].create_time
    string    精修后处理成果数据的创建时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].update_time
    string    精修后处理成果数据的更新时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  refine_products.[N].tenant_domain_id
    string    华为云IAM租户账号ID。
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
  "page": {
    "limit": 0,
    "offset": 0,
    "total": 0
  },
  "refine_products": [
    {
      "create_time": "string",
      "id": "string",
      "name": "string",
      "product_details": [
        {
          "files": [
            "string"
          ],
          "storage_size_byte": 0,
          "type": "string"
        }
      ],
      "status": "string",
      "storage_size_byte": 0,
      "subtask_info": {
        "completed_time": "string",
        "create_time": "string",
        "subtask_id": "string",
        "subtask_name": "string"
      },
      "task_info": {
        "task_exec_end_time": "string",
        "task_exec_start_time": "string",
        "task_id": "string",
        "task_name": "string",
        "task_params": "string",
        "workspace_id": "string"
      },
      "tenant_domain_id": "string",
      "update_time": "string"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
