# ListAimTemplateMaterials

根据用户提供的过滤条件，查询模板素材列表。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/template-materials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页展示的条数。
  --offset
    required    integer    query    翻页页数，从1开始。
  --resource_type
    required    string    query    资源类型。
    - image：表示图片
    - video：表示视频
  --aim_resource_id
    optional    string    query    资源ID。
  --file_name
    optional    string    query    文件名称。
  --material_id
    optional    string    query    素材ID。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimTemplateMaterials --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimTemplateMaterials --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "aim_resource_id": "value",
    "file_name": "value",
    "limit": 1,
    "material_id": "value",
    "offset": 1,
    "resource_type": "value"
  }
}
```

```bash
hcloud KooMessage ListAimTemplateMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.page_info.offset
    integer    翻页页数，从1开始。
  data.page_info.limit
    integer    每页展示的条数。
  data.page_info.total
    integer    总条数。
  data.results.[N].id
    string    素材ID。
  data.results.[N].created_at
    string    创建时间。
  data.results.[N].resource_type
    string    资源类型。
    - image：表示图片
    - video：表示视频
    - thumbnail：表示缩略图
  data.results.[N].file_name
    string    文件名称。
  data.results.[N].aim_resource_id
    string    资源ID。
  data.results.[N].obs_object_key
    string    从OBS返回的文件Key。
  data.results.[N].obs_file_url
    string    文件访问路径。
  data.results.[N].image_rate
    string    图像比例。
    - oneToOne：指1:1比例
    - sixteenToNine：指16:9比例
    - threeToOne：指3:1比例
    - fortyEightToSixtyFive：指48:65比例
    - twentyOneToNine：指21:9比例
  data.results.[N].description
    string    素材详细描述。
  data.results.[N].thumbnail.id
    string    缩略图ID。
  data.results.[N].thumbnail.created_at
    string    创建时间。
  data.results.[N].thumbnail.is_primary
    integer    是否作为视频素材封面。
    - 0：否
    - 1：是
  data.results.[N].thumbnail.resource_type
    string    资源类型，image：表示图片。
  data.results.[N].thumbnail.file_name
    string    文件名称。
  data.results.[N].thumbnail.aim_resource_id
    string    资源ID。
  data.results.[N].thumbnail.obs_object_key
    string    从OBS返回的文件Key。
  data.results.[N].thumbnail.obs_file_url
    string    文件访问路径。
  data.results.[N].thumbnail.image_rate
    string    图像比例。
    - oneToOne：指1:1比例
    - sixteenToNine：指16:9比例
    - threeToOne：指3:1比例
    - fortyEightToSixtyFive：指48:65比例
    - twentyOneToNine：指21:9比例
    - threeToFour：指3:4比例
  data.results.[N].thumbnail.is_auto_gen
    integer    缩略图是否自动从系统生成。
  data.results.[N].thumbnail.description
    string    缩略图的详细描述。
  data.results.[N].thumbnail.size
    integer    缩略图所占空间大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "page_info": {
      "limit": 2,
      "offset": 1,
      "total": 185
    },
    "results": [
      {
        "aim_resource_id": "691996319597764608",
        "created_at": "2022-06-01 23:13:09.0",
        "description": null,
        "file_name": "2_cropped_ducky.jpg",
        "id": "2bb938ae-33d0-4429-a849-458e650b9d76",
        "image_rate": "oneToOne",
        "obs_file_url": "https://cn-north-4-km-template.obs.cn-north-4.myhuaweicloud.com:443/2_cropped_ducky-698756331828305.jpg?AccessKeyId=NTC2D0Y60ZYE54XXT23R\u0026Expires=1655431901\u0026Signature=FatQpd3PHMjMV5KaDzxaySseLKI%3D",
        "obs_object_key": "2_cropped_ducky-698756331828305.jpg",
        "resource_type": "image",
        "thumbnail": null
      },
      {
        "aim_resource_id": "691996313788653569",
        "created_at": "2022-06-01 23:13:08.0",
        "description": null,
        "file_name": "2_cropped_ducky.jpg",
        "id": "9ce7491f-b991-4789-95ed-d4ca2b505c73",
        "image_rate": "oneToOne",
        "obs_file_url": "https://cn-north-4-km-template.obs.cn-north-4.myhuaweicloud.com:443/2_cropped_ducky-698683534539006.jpg?AccessKeyId=NTC2D0Y60ZYE54XXT23R\u0026Expires=1655431901\u0026Signature=P6xQaLtJkW7mpd1b2Mwde3Zmv2k%3D",
        "obs_object_key": "2_cropped_ducky-698683534539006.jpg",
        "resource_type": "image",
        "thumbnail": null
      }
    ]
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
