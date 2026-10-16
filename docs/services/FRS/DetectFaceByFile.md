# DetectFaceByFile

人脸检测是对输入图片进行人脸检测和分析，输出人脸在图像中的位置、人脸关键点位置和人脸关键属性。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 01 /v2/{{project_id}}/face-detect`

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
  --image_file
    required    file    formData    本地图片文件，图片不能超过8MB。上传文件时，请求格式为multipart。
  --attributes
    optional    string    formData    是否返回人脸属性，希望获取的属性列表，多个属性间使用逗号（,）隔开。目前支持的属性有：
    • 1：性别
    • 2：年龄
    • 4：装束（帽子、眼镜）
    • 6：口罩
    • 7：发型
    • 8：胡须
    • 11：图片类型
    • 12：质量
    • 13：表情
    • 21：人脸图片旋转角（顺时针偏转角度），支持0°、90°、180°和270°图片旋转
```

## 请求示例

1. 执行 `hcloud FRS DetectFaceByFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS DetectFaceByFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "attributes": "value",
    "image_file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FRS DetectFaceByFile --cli-profile=profileName --cli-jsonInput=request.json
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
  faces.[N].attributes.gender
    string    性别：
    • male：男性
    • female：女性
  faces.[N].attributes.dress.glass
    string    是否带眼镜：
    • yes：带眼镜
    • dark：带墨镜
    • none：未戴眼镜
    • unknown：未知
  faces.[N].attributes.dress.hat
    string    是否戴帽子：
    • yes：戴帽子
    • none：未戴帽子
    • unknown：未知
  faces.[N].attributes.glass
    string    是否带眼镜：
    • yes：带眼镜
    • dark：带墨镜
    • none：未戴眼镜
    • unknown：未知
  faces.[N].attributes.hat
    string    是否戴帽子：
    • yes：戴帽子
    • none：未戴帽子
    • unknown：未知
  faces.[N].attributes.age
    integer    年龄。
  faces.[N].attributes.mask
    string    是否戴口罩：
    • yes：戴口罩
    • none：未戴口罩
    • unknown：未知
  faces.[N].attributes.beard
    string    胡须：
    • yes：有胡须
    • none：无胡须
    • unknown：未知
  faces.[N].attributes.phototype
    string    图片类型：
    • idcard：证件照
    • monitor：摄像头监控
    • internet photo：网络图片
  faces.[N].attributes.quality.total_score
    number    人脸质量总分，取值范围[0-1]，分值越大质量越高。
  faces.[N].attributes.quality.blur
    number    模糊度，取值范围[0-1]，分值越大模糊问题越严重。
  faces.[N].attributes.quality.pose
    number    姿态，取值范围[0-1]，分值越大姿态问题越严重。
  faces.[N].attributes.quality.occlusion
    number    遮挡，取值范围[0-1]，分值越大遮挡问题越严重。
  faces.[N].attributes.quality.illumination
    number    光照，取值范围[0-1]，分值越大光照问题越严重。
  faces.[N].attributes.hair
    string    发型：
    • long：长发
    • short：短发
    • unknown：未知
  faces.[N].attributes.expression.type
    string    人脸表情类型：
    • neutral：中性
    • happy：高兴
    • fear：害怕
    • surprise：惊讶
    • sad：伤心
    • angry：生气
    • disgust：厌恶
    • unknown：图片质量问题导致未识别
  faces.[N].attributes.expression.probability
    number    表情置信度，取值范围[0-1]。
  faces.[N].attributes.face_angle
    integer    人脸图片旋转角（顺时针偏转角度），支持0°、90°、180°和270°图片旋转。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "faces": [
    {
      "bounding_box": {
        "height": 174,
        "top_left_x": 22,
        "top_left_y": 37,
        "width": 174
      }
    },
    {
      "attributes": {
        "age": 35
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0019",
  "error_msg": "The service has not been subscribed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
