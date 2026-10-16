# SearchFaceByUrl

人脸搜索是指在已有的人脸库中，查询与目标人脸相似的一张或者多张人脸，并返回相应的置信度。
支持传入图片或者faceID进行人脸搜索，如果传入的是多张人脸图片，选取图片中检测到的最大尺寸人脸作为检索的输入。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/{{project_id}}/face-sets/{{face_set_name}}/search`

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
  --filter
    optional    string    body    [过滤条件，参考[filter语法](https://support.huaweicloud.com/api-face/face_02_0014.html)。](tag:hc)
    [过滤条件，参考[filter语法](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0014.html)。](tag:hk)
  --return_fields.[N]
    optional    array<string>    body    指定返回的自定义字段。
  --sort.[N].{*}
    optional    string    body    -
  --threshold
    optional    number    body    人脸相似度阈值，低于这个阈值则不返回，取值范围0~1，一般情况下建议取值0.93，默认为0。
  --top_n
    optional    integer    body    返回查询到的最相似的N张人脸，N默认为10。
```

## 请求示例

1. 执行 `hcloud FRS SearchFaceByUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS SearchFaceByUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": "value",
    "image_url": "value",
    "return_fields": [
      {}
    ],
    "sort": [
      {
        "{*}": "value"
      }
    ],
    "threshold": 1,
    "top_n": 1
  },
  "path": {
    "face_set_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FRS SearchFaceByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  faces.[N].bounding_box.width
    integer    矩形框宽度。
  faces.[N].bounding_box.top_left_y
    integer    矩形框左上角纵坐标。
  faces.[N].bounding_box.top_left_x
    integer    矩形框左上角横坐标。
  faces.[N].bounding_box.height
    integer    矩形框高度。
  faces.[N].similarity
    number    人脸搜索时用于被检索的相似度。
  faces.[N].external_fields
    object    用户添加的额外自定义字段。
  faces.[N].external_image_id
    string    人脸所在的外部图片ID。
  faces.[N].face_id
    string    人脸ID，由系统内部生成的唯一ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "faces": [
    {
      "bounding_box": {
        "height": 170,
        "top_left_x": 20,
        "top_left_y": 37,
        "width": 170
      },
      "external_fields": {
        "id": "home",
        "timestamp": 12
      },
      "external_image_id": "123",
      "face_id": "6KLB1Ktu",
      "similarity": 0.996146
    },
    {
      "bounding_box": {
        "height": 170,
        "top_left_x": 20,
        "top_left_y": 37,
        "width": 170
      },
      "external_fields": {
        "id": "home1",
        "timestamp": 12
      },
      "external_image_id": "12",
      "face_id": "PexOpqRj",
      "similarity": 0.996146
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0021",
  "error_msg": "The URL is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
