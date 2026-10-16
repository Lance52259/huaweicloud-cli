# ShowDocWatermarkByAddress

支持对已嵌入文字暗水印的WORD(.docx)，PPT(.pptx)，EXCEL(.xlsx)，PDF(.pdf)类型的文档进行水印提取，用户传入待提取水印的文档地址（目前支持OBS），DSC服务以JSON的格式返回从文档里提取的出的文字暗水印内容。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/doc-address/watermark/extract`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --doc_type
    required    string    body    待提取水印的文档类型
  --region_id
    required    string    body    项目所在region的id，如：xx-xx-1。
  --src_file
    required    string    body    待提取文字暗水印的文档的地址，当前只支持华为云OBS对象，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.doc**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.doc为对象全路径名。
  --file_password
    optional    string    body    解密文件的密码， 最大支持长度256。如果Office文档有读密码或域控的权限密码，请输入读密码，或者有读权限的域控密码。
```

## 请求示例

1. 执行 `hcloud DSC ShowDocWatermarkByAddress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowDocWatermarkByAddress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "doc_type": "value",
    "file_password": "value",
    "region_id": "value",
    "src_file": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowDocWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  watermark
    string    暗水印内容，长度不超过32个字节
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "watermark": "blind_watermark"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DSC.00000007",
  "error_msg": "File format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
