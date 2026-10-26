# ShowFacesByLimit

查询指定人脸库中人脸信息。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`GET 05 /v2/{{project_id}}/face-sets/{{face_set_name}}/faces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --limit
    required    integer    query    读取多少条，默认为5。
  --offset
    required    integer    query    从第几条数据读起，默认为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FRS ShowFacesByLimit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS ShowFacesByLimit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "face_set_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FRS ShowFacesByLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  face_set_id
    string    人脸库ID，随机生成的包含八个字符的字符串。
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
  "face_set_name": "showFaceSet",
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
        "number": 122,
        "timestamp": 12
      },
      "external_image_id": "aIzRAa58",
      "face_id": "cFydu4d2"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0303",
  "error_msg": "The face id is not exist, checkout your input."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
