# RunImageWisedesignCombine

智能设计图像合图服务

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-wisedesign-combine`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --canvas_h
    required    integer    body    画布的高度
  --canvas_w
    required    integer    body    画布的宽度
  --layers.[N].id
    required    integer    body    图层标识，范围5个图层以内, 0 代表背景层
  --layers.[N].backgroundattrs.backgroundtype
    optional    string    body    背景类型：color-颜色，image-背景图，transparent-透明，默认为transparent-透明
  --layers.[N].backgroundattrs.color
    optional    string    body    RGB值 如#FFFFFF为白色
  --layers.[N].backgroundattrs.image
    optional    string    body    背景内容，base64编码，要求base64编码最长边最大3000px，支持JPG/PNG/BMP/JPEG格式
  --layers.[N].backgroundattrs.url
    optional    string    body    与image二选一
    
    图片的URL路径，目前支持：
    
    - 公网HTTP/HTTPS URL
    
    - 华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-moderation/moderation_03_0020.html)](tag:hc)[[配置OBS服务的访问权限](https://support.huaweicloud.com/intl/zh-cn/api-moderation/moderation_03_0020.html)](tag:hk)。
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。
    > - lmage不支持跨区域OBS，OBS的区域需要和服务保持一致。
  --layers.[N].flipx
    optional    boolean    body    是否水平翻转，默认值为false
  --layers.[N].flipy
    optional    boolean    body    是否垂直翻转，默认值为false
  --layers.[N].h
    optional    integer    body    图层高度，单位为px，默认为上传图片的高度
  --layers.[N].image_base64
    optional    string    body    非背景图的图像数据，base64编码，要求base64编码最长边最大3000px，支持JPG/PNG/BMP/JPEG格式
  --layers.[N].image_url
    optional    string    body    与image_base64二选一
    
    图片的URL路径，目前支持：
    
    - 公网HTTP/HTTPS URL
    
    - 华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-moderation/moderation_03_0020.html)](tag:hc)[[配置OBS服务的访问权限](https://support.huaweicloud.com/intl/zh-cn/api-moderation/moderation_03_0020.html)](tag:hk)。
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。
    > - lmage不支持跨区域OBS，OBS的区域需要和服务保持一致。
  --layers.[N].opacity
    optional    number    body    图层透明度，范围[0, 1]，默认为1
  --layers.[N].rotate
    optional    integer    body    图层旋转角度，范围[-180, +180]，默认为0
  --layers.[N].w
    optional    integer    body    图层宽度，单位为px，默认为上传图片的宽度
  --layers.[N].x
    optional    integer    body    图层左上角的横坐标位置，单位为px，默认为0
  --layers.[N].y
    optional    integer    body    图层左上角的纵坐标位置，单位为px，默认为0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Image RunImageWisedesignCombine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image RunImageWisedesignCombine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "canvas_h": 500,
    "canvas_w": 500,
    "layers": [
      {
        "backgroundattrs": {
          "backgroundtype": "image",
          "color": "#FFFFFF",
          "image": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA...",
          "url": ""
        },
        "flipx": false,
        "flipy": false,
        "h": 50,
        "id": 0,
        "image_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA...",
        "image_url": "",
        "opacity": 0.8,
        "rotate": 150,
        "w": 50,
        "x": 0,
        "y": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Image RunImageWisedesignCombine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_base64
    string    图片合成后图像的64位编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA..."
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
