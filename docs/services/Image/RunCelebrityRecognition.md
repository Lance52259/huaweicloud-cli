# RunCelebrityRecognition

分析并识别图片中包含的政治人物、明星及网红人物，返回人物信息及人脸坐标。

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/celebrity-recognition`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image
    optional    string    body    与url二选一
    
    图片文件Base64编码字符串。要求base64编码后大小不超过10M。
    
    政治人物检测人脸部分不小于40*40像素。
    
    支持JPG/PNG/BMP格式。
  --threshold
    optional    number    body    置信度的阈值（0~1），低于此置信数的标签，将不会返回。
    
    默认值：0.9。
  --url
    optional    string    body    与image二选一
    
    图片的URL路径，目前支持：
    
    - 公网HTTP/HTTPS URL
    
    - 华为云OBS提供的URL，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。详请参见[配置OBS服务的访问权限](https://support.huaweicloud.com/api-image/image_03_0037.html)。
    
    > - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    > - 请保证被检测图片所在的存储服务稳定可靠，建议您使用华为云OBS存储。
```

## 请求示例

```bash
hcloud Image RunCelebrityRecognition --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "confidence": 0.44977834820747375,
      "face_detail": {
        "h": 280,
        "w": 186,
        "x": 163,
        "y": 117
      },
      "label": "xxx"
    }
  ]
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
