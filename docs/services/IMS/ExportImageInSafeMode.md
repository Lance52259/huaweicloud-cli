# ExportImageInSafeMode

该接口为扩展接口，用于用户将自己的私有镜像导出到指定的OBS桶中。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/{{image_id}}/file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    镜像ID。
  --bucket_url
    required    string    body    目的文件的URL，格式：<bucket>:<file>。
    说明：此处的OBS桶和镜像文件的存储类别必须是OBS标准存储。
  --file_format
    required    string    body    文件格式，支持qcow2、vhd、zvhd和vmdk。
  --is_quick_export
    optional    boolean    body    是否使用快速导出，取值为true或者false。
    说明：若使用快速导出，则无法指定file_format参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS ExportImageInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ExportImageInSafeMode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_url": "string",
    "file_format": "qcow2",
    "is_quick_export": true
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS ExportImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
