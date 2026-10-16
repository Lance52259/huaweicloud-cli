# UploadMedia

支持用户上传图片资源。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/media/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file
    required    file    formData    图片资源。
    
    > 文件格式与文件名后缀需保持一致，请勿修改原始文件后缀，否则导致资源上传失败。
  --file_type
    required    string    formData    文件类型。
    - PUB_LOGO：上传服务号LOGO。支持jpg、bmp、png和jpeg格式，分辨率大于等于240*240且比例为1:1，大小不超过100K。
    - BG_IMAGE：上传服务号主页背景图。支持jpg、bmp、png和jpeg格式，分辨率大于等于1440*810且比例为16:9，大小不超过4M。
    - FASTAPP_LOGO：上传快应用LOGO。支持jpg、bmp、png和jpeg格式，分辨率大于等于192*192且比例为1:1，大小不超过4M。
    - OTHER：上传授权证明和营业执照等
```

## 请求示例

1. 执行 `hcloud KooMessage UploadMedia --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UploadMedia --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "file_type": "value"
  }
}
```

```bash
hcloud KooMessage UploadMedia --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.resource_type
    integer    资源类型。
    - 1：图片
  data.resource_id
    string    资源ID。
  data.resource_url
    string    资源路径。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "auth_resource_url": "https://cn-north-4-km-aim-sa.obs.cn-north-4.myhuaweicloud.com:443/AimSauploadService/0ee8432935c84290bd67993ac7059ed720220530-141334%28WeLinkPC%29.png?AccessKeyId=2PPEAYTMASZKZJIIEMPR\u0026Expires=1654661170\u0026Signature=y9f8j54CiJKxVjveR2Klv7TGS%2BY%3D",
    "resource_id": "708feafdf1354805bd66e7fddc678dc3",
    "resource_type": null,
    "resource_url": "AimSauploadService/0ee8432935c84290bd67993ac7059ed720220530-141334(WeLinkPC).png"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
