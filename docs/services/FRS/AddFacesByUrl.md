# AddFacesByUrl

添加人脸到人脸库中。将单张图片中的人脸添加至人脸库中，支持添加最大人脸或所有人脸。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/{{project_id}}/face-sets/{{face_set_name}}/faces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。FRS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。当前仅支持按需计费模式。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用FRS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用FRS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用FRS服务，账单的企业项目会被分类到"default"中。
  --face_set_name
    required    string    path    人脸库名称。
  --image_url
    required    string    body    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/api-face/face_02_0006.html)。](tag:hc)
    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0006.html)。](tag:hk)
  --external_fields
    optional    object    body    根据用户自定义数据类型，填入相应的数值。
    创建faceset时定义该字段，Json字符串不校验重复性，参考[[自定义字段](https://support.huaweicloud.com/api-face/face_02_0012.html)。](tag:hc)[[自定义字段](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0012.html)。](tag:hk)
  --external_image_id
    optional    string    body    用户指定的图片外部ID，与当前图像绑定。用户没提供，系统会生成一个。
    该ID长度范围为1～36位，可以包含字母、数字、中划线或者下划线，不包含其他的特殊字符。
  --single
    optional    boolean    body    是否将图片中的最大人脸添加至人脸库。可选值包括:
    • true: 传入的单张图片中如果包含多张人脸，则只将最大人脸添加到人脸库中。
    • false: 默认为false。传入的单张图片中如果包含多张人脸，则将所有人脸添加至人脸库中。
```

## 请求示例

1. 执行 `hcloud FRS AddFacesByUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS AddFacesByUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "external_fields": "value",
    "external_image_id": "value",
    "image_url": "value",
    "single": true
  },
  "path": {
    "face_set_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FRS AddFacesByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  face_set_id
    string    人脸库ID。
    调用失败时无此字段。
  face_set_name
    string    人脸库名称。
    调用失败时无此字段。
  faces.[N].bounding_box.width
    integer    矩形框宽度。
  faces.[N].bounding_box.top_left_y
    integer    矩形框左上角纵坐标。
  faces.[N].bounding_box.top_left_x
    integer    矩形框左上角横坐标。
  faces.[N].bounding_box.height
    integer    矩形框高度。
  faces.[N].external_fields
    object    用户添加的额外字段。
  faces.[N].external_image_id
    string    人脸所在的外部图片ID。
  faces.[N].face_id
    string    人脸ID，由系统内部生成的唯一ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "face_set_id": "T785tx1N",
  "face_set_name": "test1",
  "faces": [
    {
      "bounding_box": {
        "height": 63,
        "top_left_x": 221,
        "top_left_y": 100,
        "width": 63
      },
      "external_fields": {
        "id": "home",
        "timestamp": 12
      },
      "external_image_id": "Xr0phyap",
      "face_id": "JLa9hYLl"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0404",
  "error_msg": "Detect no face, can not add it to face set."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
