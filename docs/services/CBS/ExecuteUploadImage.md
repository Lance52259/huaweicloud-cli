# ExecuteUploadImage

上传图片并生成图片链接，图片需小于10m；
同一个视频同时最多支持50张插图。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human/video/{{video_id}}/upload/image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_id
    required    string    path    视频id
  --name
    required    string    query    图片名
  --file
    required    file    formData    图片
```

## 请求示例

1. 执行 `hcloud CBS ExecuteUploadImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteUploadImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "video_id": "value"
  },
  "query": {
    "name": "value"
  }
}
```

```bash
hcloud CBS ExecuteUploadImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    视频id
  id
    string    图片id
  name
    string    -
  url
    string    访问地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "c4f1d8a5-36b4-4076-be43-b69f104054d8",
  "name": "12345",
  "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/5e01106a-86ff-44b6-8c18-8ebc0faedd5f.JPEG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668840860\u0026Signature=fZk2SHAqpMgDxUFOxqavHtjGS%2B8%3D"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0003",
  "error_msg": "This resource Id:[33dbe0e2-bb9b-4efc-a420-34acd78a5bb6] does not exist."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CBS.0004",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
