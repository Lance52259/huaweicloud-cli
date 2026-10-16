# ShowDocWatermark

对已嵌入文字暗水印的WORD(.docx)，PPT(.pptx)，EXCEL(.xlsx)，PDF(.pdf)类型的文档进行文字暗水印提取，用户以formData的格式传入待提取水印的文件，DSC服务以JSON的格式返回从文档里提取的出的文字暗水印内容。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/doc/watermark/extract`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --doc_type
    required    string    formData    待提取水印的文档类型
  --file
    required    file    formData    上传要提取水印的文档
  --file_password
    optional    string    formData    解密文件的密码， 最大支持长度256。如果Office文档有读密码或域控的权限密码，请输入读密码，或者有读权限的域控密码。
```

## 请求示例

1. 执行 `hcloud DSC ShowDocWatermark --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowDocWatermark --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "doc_type": "value",
    "file": "path/to/file",
    "file_password": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowDocWatermark --cli-profile=profileName --cli-jsonInput=request.json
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
  "watermark": "mark!"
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
