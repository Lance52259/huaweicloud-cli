# ListReal3DProducts

查询实景三维成果影像列表。返回成果影像查询结果以更新时间倒序排列，支持根据以下条件查询：
- product_name：成果影像名称，模糊匹配。
- product_id：成果影像ID，精确匹配。
- offset：查询记录偏移量，设置忽略前面多少个记录，缺省值为0。
- limit：查询返回的记录条数，缺省值为10。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页大小。
  --offset
    optional    integer    query    偏移量。查询时忽略的记录数量。
  --product_id
    optional    string    query    成果影像ID。
  --product_name
    optional    string    query    成果影像名称。支持模糊搜索。
```

## 请求示例

1. 执行 `hcloud KooMap ListReal3DProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListReal3DProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "product_id": "value",
    "product_name": "value"
  }
}
```

```bash
hcloud KooMap ListReal3DProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  products.[N].id
    string    成果影像ID。
  products.[N].name
    string    成果影像名称。
  products.[N].status
    string    成果影像状态。
    
    - preparing：准备中。处于该状态表示成果模型数据正在准备，需要在该状态后才能下载、删除。
    - available：可用。处于该状态时成果模型可以下载、删除。
    - deleting：删除中。成果模型正在删除。
  products.[N].folder_code
    string    倾斜影像编码。
  products.[N].task_info.task_id
    string    任务ID。
  products.[N].task_info.task_name
    string    任务名称。
  products.[N].task_info.task_params
    string    任务建模参数。
  products.[N].task_info.task_exec_start_time
    string    任务执行开始时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  products.[N].task_info.task_exec_end_time
    string    任务执行结束时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  products.[N].product_detail.[N].type
    string    文件类型。
    
    - mesh_osgb：纹理模型格实景三维模型输出.osgb三维预览文件。
    - mesh_obj：纹理模型格实景三维模型输出.obj三维模型文件。
    - nerf_osgb：显式辐射场实景三维模型输出.osgb三维预览文件。
    - nerf_obj：显式辐射场实景三维模型输出.obj三维模型文件。
    - metadata: metadata.xml文件，用于模型坐标校准。
  products.[N].product_detail.[N].storage_size_byte
    number    文件占用存储空间大小（字节）。
  products.[N].product_detail.[N].files.[N]
    array<string>    文件名称列表。
  products.[N].storage_size_byte
    number    成果影像占用存储空间大小（字节）。
  products.[N].create_time
    string    创建时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  products.[N].update_time
    string    更新时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  products.[N].tenant_domain_id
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
    "limit": 1,
    "offset": 0,
    "total": 47
  },
  "products": [
    {
      "create_time": "2023-07-28T02:34:45Z",
      "folder_code": "fa693df75e0e47c88c8eefb2c639axxx",
      "folder_info": "{\"folder_name\":\"AUTO_api_1981c24729f611ee947ef86365693xxx\",\"folder_alias\":\"19ae9fbb29f611ee98dff863656935b3\",\"create_time\":\"2023-07-24T07:46:18Z\",\"folder_desc\":\"api\"}",
      "id": "b6fbb5c6b7ba4b89aaeadfaba3df7xxx",
      "name": "AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445",
      "product_details": [
        {
          "files": [
            "MESH_OSGB_AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445-Tile_+000~+000.zip",
            "MESH_OSGB_AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445-Tile_+001~+001.zip",
            "MESH_OSGB_AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445-Tile_+002~+002.zip",
            "MESH_OSGB_AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445-Tile_+003~+003.zip",
            "MESH_OSGB_AUTO_api_1981c24729f611ee947ef863656935b3_546454_20230728103445-Tile_+004~+004.zip"
          ],
          "storage_size_byte": 0,
          "type": "mesh_osgb"
        },
        {
          "files": [],
          "storage_size_byte": 0,
          "type": "mesh_obj"
        }
      ],
      "status": "preparing",
      "storage_size_byte": null,
      "task_info": "{\"task_exec_end_time\":\"2023-07-28T02:34:21Z\",\"task_exec_start_time\":\"2023-07-28T01:53:00Z\",\"task_id\":\"db9743d353c741478fd4cfc725081a6f\",\"task_name\":\"546454\",\"task_params\":\"{\\\"accuracy\\\":\\\"High\\\",\\\"mesh_accuracy\\\":\\\"1\\\",\\\"key_point_limit\\\":\\\"40000\\\",\\\"tie_point_limit\\\":\\\"4000\\\"}\",\"task_status\":\"SUCCESS\",\"task_type\":\"REAL3D-UNCTRL\"}",
      "tenant_domain_id": "234602bf93714dcba145eaa45686exxx",
      "update_time": "2023-07-28T02:34:45Z"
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
