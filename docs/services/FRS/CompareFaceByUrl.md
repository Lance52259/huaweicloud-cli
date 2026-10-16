# CompareFaceByUrl

人脸比对是将两个人脸进行比对，来判断是否为同一个人，返回比对置信度。如果传入的图片中包含多个人脸，选取最大的人脸进行比对。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/{{project_id}}/face-compare`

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
  --image1_url
    required    string    body    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/api-face/face_02_0006.html)。与image1_file、image1_base64三选一](tag:hc)
    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0006.html)。与image1_file、image1_base64三选一](tag:hk)
  --image2_url
    required    string    body    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/api-face/face_02_0006.html)。与image2_file、image2_base64三选一](tag:hc)
    [图片的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0006.html)。与image2_file、image2_base64三选一](tag:hk)
```

## 请求示例

```bash
hcloud FRS CompareFaceByUrl --cli-profile=profileName --project_id=value --image1_url=value --image2_url=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image1_face.bounding_box.width
    integer    矩形框宽度。
  image1_face.bounding_box.top_left_y
    integer    矩形框左上角纵坐标。
  image1_face.bounding_box.top_left_x
    integer    矩形框左上角横坐标。
  image1_face.bounding_box.height
    integer    矩形框高度。
  image2_face.bounding_box.width
    integer    矩形框宽度。
  image2_face.bounding_box.top_left_y
    integer    矩形框左上角纵坐标。
  image2_face.bounding_box.top_left_x
    integer    矩形框左上角横坐标。
  image2_face.bounding_box.height
    integer    矩形框高度。
  similarity
    number    人脸相似度，1表示最大，0表示最小，值越大表示越相似。一般情况下超过0.93即可认为是同一个人。
    调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image1_face": {
    "bounding_box": {
      "height": 174,
      "top_left_x": 22,
      "top_left_y": 37,
      "width": 174
    }
  },
  "image2_face": {
    "bounding_box": {
      "height": 118,
      "top_left_x": 94,
      "top_left_y": 28,
      "width": 118
    }
  },
  "similarity": 0.4078676104545593
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0501",
  "error_msg": "Detect no face, check out your picture."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
