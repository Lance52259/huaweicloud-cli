# RunImageSuperResolution

图像数据，base64编码，输入图像范围200px ~ 1080px，支持JPG/PNG/BMP/JPEG/WEBP格式

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-super-resolution`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image
    optional    string    body    图像数据，base64编码，输入图像范围200px ~ 1080px，支持JPG/PNG/BMP/JPEG/WEBP格式
  --scale
    optional    integer    body    图片放大倍数，目前支持2、3、4，默认为2
  --url
    optional    string    body    与image_base64二选一
    
    图片的URL路径，目前支持：
    
    - 公网HTTP/HTTPS URL
    
    - 华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[[配置OBS服务的访问权限](https://support.huaweicloud.com/api-moderation/moderation_03_0020.html)](tag:hc)[[配置OBS服务的访问权限](https://support.huaweicloud.com/intl/zh-cn/api-moderation/moderation_03_0020.html)](tag:hk)。
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。
    > - lmage不支持跨区域OBS，OBS的区域需要和服务保持一致。
```

## 请求示例

```bash
hcloud Image RunImageSuperResolution --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    图像超分结果信息
  result.result_base64
    string    超分结果图片的base64码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "result_base64": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAA..."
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
