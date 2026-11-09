# RunImageWisedesignInpainting

智能设计图像修复服务

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-wisedesign-inpainting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_base64
    optional    string    body    图像数据，base64编码，要求base64编码最长边最大4000px，支持JPG/PNG/BMP/JPEG格式
  --image_url
    optional    string    body    与image_base64二选一
    
    
    图片的URL路径，目前支持：
    
    
    - 公网HTTP/HTTPS URL
    
    
    -
    华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-moderation/moderation_03_0020.html)](tag:hc)[[配置OBS服务的访问权限](https://support.huaweicloud.com/intl/zh-cn/api-moderation/moderation_03_0020.html)](tag:hk)。
    
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    
    > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。
    
    > - lmage不支持跨区域OBS，OBS的区域需要和服务保持一致。
  --polygon_coord.[N].[N].[N]
    optional    array<array<array<integer>>>    body    指定的多个待修复区域信息，每个待修复区域的类型为list[list[list[int,int]]]，待修复区域至少由3个顺时针的坐标构成。若该参数为空，则会自动识别图像中的文字部分进行修复。默认为空
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Image RunImageWisedesignInpainting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image RunImageWisedesignInpainting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA...",
    "image_url": "",
    "polygon_coord": [
      {}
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
hcloud Image RunImageWisedesignInpainting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    智能设计图像修复结果信息
  result.action
    string    请求类型
  result.image_base64
    string    修复结果图片base64
  result.task_id
    string    请求的任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "action": "inpainting",
    "image_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA...",
    "task_id": 20221027333371347000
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
