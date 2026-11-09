# CopyImageCrossRegion

该接口为扩展接口，用户在一个区域制作的私有镜像，可以通过跨Region复制镜像将镜像复制到其他区域，在其他区域发放相同类型的云服务器，帮助用户实现区域间的业务迁移。
该接口为异步接口，返回job_id说明任务下发成功，查询异步任务状态，如果是success说明任务执行成功，如果是failed说明任务执行失败。
如何查询异步任务，请参见异步任务进度查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v1/cloudimages/{{image_id}}/cross_region_copy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    镜像ID
  --agency_name
    required    string    body    IMS服务委托名称。
  --name
    required    string    body    镜像名称
  --project_name
    required    string    body    目的区域的项目名称。
  --region
    required    string    body    目的区域的Region ID。
  --description
    optional    string    body    镜像描述信息。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --vault_id
    optional    string    body    存储库ID。如果是整机镜像，则在跨Region复制镜像时，为必选参数，需传入该值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS CopyImageCrossRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CopyImageCrossRegion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "ims_copy_image",
    "description": "test copy",
    "name": "ims_encrypted_copy3",
    "project_name": "cn-shenzhen-1",
    "region": "cn-shenzhen-1",
    "vault_id": "6yhtb5df-1bc3-4c3f-893e-3e4716yhgt61"
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS CopyImageCrossRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
