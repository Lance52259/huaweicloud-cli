# RunImageMediaTagging

自然图像的语义内容非常丰富，一个图像包含多个标签内容，图像标签服务准确识别自然图片中数百种场景、上千种通用物体及其属性，让智能相册管理、照片检索和分类、基于场景内容或者物体的广告推荐等功能更加直观。使用时用户发送待处理图片，返回图片标签内容及相应置信度。

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/media-tagging`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image
    optional    string    body    与url二选一
    
    图像数据，base64编码，要求base64编码后大小不超过10M，最短边至少15px，最长边最大4096px，支持JPG/PNG/BMP格式。
  --language
    optional    string    body    zh：返回标签的语言类型为中文。
    
    en：返回标签的语言类型为英文。
    
    默认值为zh。
  --limit
    optional    integer    body    最多返回的tag数（取值范围：1~150），默认值： 10。
  --threshold
    optional    number    body    置信度的阈值（0~100），低于此置信数的标签，将不会返回。
    
    默认值：60。
    
    最小值：0。
    
    最大值：100。
    
    默认值：0。
  --url
    optional    string    body    与image二选一
    
    图片的URL路径，目前支持：
    
    - 公网HTTP/HTTPS URL
    
    - 华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-image/image_03_0037.html)](tag:hc)[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-image/image_03_0037.html)](tag:hk)。
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。 > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。 > - lmage不支持跨区域OBS，OBS的区域需要和服务保持一致。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Image RunImageMediaTagging --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image RunImageMediaTagging --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEaAAUAAAABAAAAYgEbAA...\n",
    "language": "zh",
    "limit": 5,
    "threshold": 1,
    "url": ""
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Image RunImageMediaTagging --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "tags": [
      {
        "confidence": "37.51",
        "i18n_tag": {
          "en": "person",
          "zh": "人"
        },
        "i18n_type": {
          "en": "Human",
          "zh": "人类"
        },
        "instances": [
          {
            "bounding_box": {
              "height": 133.32496056189905,
              "top_left_x": 53.134917332575874,
              "top_left_y": 254.21347984900842,
              "width": 117.5866567171537
            },
            "confidence": "92.38"
          }
        ],
        "tag": "人",
        "type": "人类"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0005",
  "error_msg": "The service does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
