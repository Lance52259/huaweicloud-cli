# RunImageWisedesignCrop

智能设计图像裁剪服务

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-wisedesign-crop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

```bash
hcloud Image RunImageWisedesignCrop --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    智能设计商品图像裁剪结果信息
  result.box
    array    裁剪结果框，有四个整型数值，分别代表左上角横坐标、左上角纵坐标、右下角横坐标、右下角纵坐标，示例：[x_min, y_min, x_max, y_max]
  result.image_base64
    string    裁剪后图像的64位编码
  result.task_id
    string    请求的任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "box": [
      0,
      0,
      100,
      100
    ],
    "image_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA...",
    "task_id": 820221027333371300000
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
