# CopyImageInRegionInSafeMode

该接口为扩展接口，主要用于用户将一个已有镜像复制为另一个镜像。复制镜像时，可以更改镜像的加密等属性，以满足不同的场景。
该接口为异步接口，返回job_id说明任务下发成功，查询异步任务状态，如果是success说明任务执行成功，如果是failed说明任务执行失败。如何查询异步任务，请参见异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/{{image_id}}/copy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    镜像ID
  --name
    required    string    body    镜像名称
  --cmk_id
    optional    string    body    加密密钥。默认为空。
  --description
    optional    string    body    镜像描述信息。_description参数说明请参考镜像属性。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。
    取值为0或无该值，表示属于default企业项目。
    取值为UUID，表示属于该UUID对应的企业项目。关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS CopyImageInRegionInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CopyImageInRegionInSafeMode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cmk_id": "string",
    "description": "test copy",
    "enterprise_project_id": "bd66288c-9081-460a-8227-4cbd0c814cb4",
    "name": "ims_encrypted_copy3"
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS CopyImageInRegionInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
