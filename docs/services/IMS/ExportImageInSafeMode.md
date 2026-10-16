# ExportImageInSafeMode

该接口为扩展接口，用于用户将自己的私有镜像导出到指定的OBS桶中。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2.1/cloudimages/{{image_id}}/file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IMS ExportImageInSafeMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ExportImageInSafeMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_url": "value",
    "file_format": "value",
    "is_quick_export": true
  },
  "path": {
    "image_id": "value"
  }
}
```

```bash
hcloud IMS ExportImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
