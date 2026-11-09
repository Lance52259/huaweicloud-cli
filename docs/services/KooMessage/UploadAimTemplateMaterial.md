# UploadAimTemplateMaterial

支持用户上传模板使用的图片或者视频。

> 单个租户资源空间为10GB，包括回收站内容，请及时清理无用资源，防止资源浪费。
> 请求中所有字符串不允许携带“<”、“>”或多个空格。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/template-materials`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --file_type
    required    string    body    文件类型。
    - url：资源为URL链接地址
    - stream：资源为多媒体资源文件流的BASE64编码，需要带资源类型前缀，样例："data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/4gIoSUNDX1BST0ZJTEUAAQEAAAIYAAAAAAQwAABtbnRyUkdCIFhZWiAAAAAAAAAAAAAAAABhY3NwAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAQAA9tYAAQAAAADTLQ..."，样例过长，未显示全部
  --resource_type
    required    string    body    资源类型。
    
    - image：图片
    - video：视频
    - thumbnail：缩略图
    
    > 图片支持png、jpeg、jpg格式，最大2M;
    > 视频支持格式mp4，大小不超过7M，建议时长不超过33S;
    > 缩略图支持png、jpeg、jpg格式，大小不超过100K。
  --description
    optional    string    body    描述。
  --file_name
    optional    string    body    文件名称。
    
    > file_type=stream时，file_name必填。
  --file_stream
    optional    string    body    文件资源码流。
    
    > file_type=stream时，file_stream为必填。
  --file_url
    optional    string    body    文件URL。
    
    > file_type=url时，file_url为必填。URL地址必须包含文件格式的后缀，例如：jpg、jpeg，大小写后缀都支持。
  --image_rate
    optional    string    body    图像比例。
    - oneToOne：指1:1比例
    - sixteenToNine：指16:9比例
    - threeToOne：指3:1比例
    - fortyEightToSixtyFive：指48:65比例
    - twentyOneToNine：指21:9比例
    - threeToFour：指3:4比例
    
    > resource type=image时，image_rate必填。
  --material_id
    optional    string    body    素材ID。
    > resource_type=thumbnail时，material_id必填，填写内容为上传视频资源返回的material_id字段的值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage UploadAimTemplateMaterial --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UploadAimTemplateMaterial --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "file_name": "batman-icon-29.jpg",
    "file_stream": "string",
    "file_type": "string",
    "file_url": "https://icon-library.com/images/batman-icon/batman-icon-29.jpg",
    "image_rate": "string",
    "material_id": "string",
    "resource_type": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage UploadAimTemplateMaterial --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.material_id
    string    模板素材ID。
  data.aim_resource_id
    string    资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "aim_resource_id": "123df45-fgfg3456-g34d",
    "material_id": "24267112-21d7-468f-aa58-eaf00af2d3b2"
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
