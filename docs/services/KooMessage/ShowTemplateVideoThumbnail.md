# ShowTemplateVideoThumbnail

根据用户提供的过滤条件，查询视频模板封面图资源列表。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/template-material-thumbnails`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --aim_resource_id
    required    string    query    目标资源ID。
```

## 请求示例

```bash
hcloud KooMessage ShowTemplateVideoThumbnail --cli-profile=profileName --aim_resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态，固定200。
  message
    string    状态描述。
  data.[N].id
    string    视频封面图ID。
  data.[N].created_at
    string    创建时间。
  data.[N].is_primary
    integer    是否作为视频素材封面。
    - 0：否
    - 1：是
  data.[N].file_name
    string    文件名称。
  data.[N].aim_resource_id
    string    资源ID。
  data.[N].obs_object_key
    string    从OBS返回的文件Key。
  data.[N].image_rate
    string    图像比例。
    - oneToOne：指1:1比例
    - sixteenToNine：指16:9比例
    - threeToOne：指3:1比例
    - fortyEightToSixtyFive：指48:65比例
    - twentyOneToNine：指21:9比例
    - threeToFour：指3:4比例
  data.[N].is_auto_gen
    integer    视频封面图是否自动从系统生成。
    - 0：系统自动生成
    - 1：上传自定义
  data.[N].description
    string    视频封面图的详细描述。
  data.[N].obs_bucket_name
    string    OBS桶名称。
  data.[N].domain_id
    string    租户ID。
  data.[N].size
    integer    素材所占空间大小。
  data.[N].obs_file_url
    string    文件访问路径。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "aim_resource_id": "HWR100046551",
      "created_at": "2023-07-04 14:31:46.0",
      "description": null,
      "file_name": "1_cropped_bg.png",
      "id": "db910127-dc96-4751-a756-001f66c6eb6f",
      "image_rate": "oneToOne",
      "is_auto_gen": 1,
      "is_primary": 1,
      "obs_object_key": "bhvdepxbjo-5355528098406562.jpg"
    },
    {
      "aim_resource_id": "HWR100034106",
      "created_at": "2023-05-27 01:27:25.0",
      "description": null,
      "file_name": "1_cropped_kahve.jpg",
      "id": "dbc604fe-c87d-4020-8791-267d9b526387",
      "image_rate": "oneToOne",
      "is_auto_gen": 0,
      "is_primary": 0,
      "obs_object_key": "ylvwpfuxtw-12013592016942369.jpg"
    }
  ],
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
