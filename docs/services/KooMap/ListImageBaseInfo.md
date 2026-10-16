# ListImageBaseInfo

根据过滤条件查询卫星影像信息列表。过滤条件有：影像名称、上传日期、影像别名、影像等级、影像状态、是否为成果数据、分页偏移量、每页显示条数。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/kmp-data/imageinfo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    formData    每页显示条数。
  --offset
    required    integer    formData    偏移量，表示从第几条记录开始查询。
  --description
    optional    string    formData    卫星影像描述。 
    格式为中英文、数字、下划线、中划线，长度为255个字符以内。
  --image_alias
    optional    string    formData    卫星影像别名列表。
    格式为中英文、数字、下划线、中划线、“.”。别名之间以“,”隔开。
  --image_date_from
    optional    string    formData    卫星影像上传起始时间。
    格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --image_date_to
    optional    string    formData    卫星影像上传截止时间。
    格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  --image_levels
    optional    string    formData    卫星影像等级列表。
    当前仅支持L1、L1A、L1B、L2、L3、L4、L5。等级之间以“,”隔开。
  --image_name
    optional    string    formData    卫星影像名称，支持模糊查询。
    格式为中英文、数字、下划线、中划线、“.”，长度100个字符以内。
  --image_status
    optional    string    formData    卫星影像迁移状态列表。 当前仅支持完成（0）、迁入中（1）、迁入失败（2）、迁出中（3）、迁出失败（4）、删除中（6）、卫星影像正在被任务使用导致删除失败（7）、网络错误导致删除失败（8）。状态之间以“,”隔开。
  --image_type
    optional    string    formData    卫星影像类型。当前仅支持全色（0）、多光谱（1）。
  --is_product
    optional    string    formData    卫星影像是否为成果数据。
    当前仅支持原始数据（0）、成果数据（1）。
  --order
    optional    string    formData    卫星影像排序规则。
    当前仅支持影像名称正序（1）、影像名称倒序（-1）、影像别名正序（2）、影像别名倒序（-2）、影像上传日期正序（3）、影像上传日期倒序（-3）。
  --raw_alias
    optional    string    formData    卫星影像别名。
    支持模糊查询，格式为中英文、数字、下划线、中划线、“.”，长度100个字符以内。
```

## 请求示例

1. 执行 `hcloud KooMap ListImageBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListImageBaseInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "description": "value",
    "image_alias": "value",
    "image_date_from": "value",
    "image_date_to": "value",
    "image_levels": "value",
    "image_name": "value",
    "image_status": "value",
    "image_type": "value",
    "is_product": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "raw_alias": "value"
  }
}
```

```bash
hcloud KooMap ListImageBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_info.[N].image_name
    string    卫星影像名称。
    支持模糊查询，格式为中英文、数字、下划线、中划线、“.”，长度100个字符以内。
  data_info.[N].is_product
    string    卫星影像是否为成果影像。
    目前只支持原始影像（0）、成果影像（1）。
  data_info.[N].image_level
    string    卫星影像等级。
    目前只支持L1、L1A、L1B、L2、L3、L4、L5。
  data_info.[N].image_status
    string    卫星影像迁移状态。
    当前仅支持完成（0）、迁入中（1）、迁入失败（2）、迁出中（3）、迁出失败（4）、删除中（6）、卫星影像正在被任务使用导致删除失败（7）、网络错误导致删除失败（8）。
  data_info.[N].image_date
    string    卫星影像成像时间。
    格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  data_info.[N].upload_date
    string    卫星影像上传时间。
    格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  data_info.[N].image_resolution
    string    卫星影像分辨率，精确到小数点后一位。
  data_info.[N].image_description
    string    卫星影像描述。
    格式为中英文、数字、下划线、中划线，长度255个字符以内。
  data_info.[N].image_id
    string    卫星影像ID。
    格式为英文、数字，长度为32。
  data_info.[N].image_type
    string    卫星影像类型。当前仅支持全色（0）、多光谱（1）。
  data_info.[N].user_name
    string    IAM用户名称。
  data_info.[N].image_alias
    string    卫星影像别名。
    格式为中英文、数字、下划线、中划线、“.”，长度255个字符以内。
  data_info.[N].product_clip
    integer    是否为矢量切割影像。当前仅支持是（1）、否（0）。
  data_info.[N].product_tile
    integer    是否为金字塔切割影像。当前仅支持是（1）、否（0）。
  data_info.[N].is_cog
    integer    是否为COG影像。当前仅支持是（1）、否（0）。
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
"{\n  \"data_info\": [\n    {\n      \"image_name\": \"影像名称\",\n      \"is_product\": \"0\",\n      \"image_level\": \"L1A\",\n      \"image_status\": \"完成\",\n      \"image_date\": \"2013-10-09T16:00:00Z\",\n      \"upload_date\": \"2022-11-09T03:02:52Z\",\n      \"image_resolution\": \"16.0\",\n      \"image_description\": \"\",\n      \"image_id\": \"9260ad8d63f84ed1a9269f56162e42a5\",\n      \"image_type\": \"1\",\n      \"user_name\": \"IAM用户名称\",\n      \"image_alias\": \"WFV3\",\n      \"product_clip\": 1,\n      \"product_tile\": 1,\n      \"is_cog\": 1\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "400",
  "error_msg": "参数不符合规范。"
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
