# UploadData

上传数据文件

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/datas/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --file
    required    file    formData    文件流对象
  --file_name
    optional    string    formData    文件名称
  --md5
    optional    string    formData    MD5
  --multipart_id
    optional    string    formData    分段上传任务id，除了第一个片段外，后续的片段都需要标识出任务id
  --part_number
    optional    string    formData    分段序号，表示第几个文件片段
  --target_folder
    optional    string    formData    目标文件夹
  --total_part
    optional    string    formData    分段总数，上传的文件总共分成了几个片段
```

## 请求示例

1. 执行 `hcloud eiHealth UploadData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UploadData/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "file_name": "value",
    "md5": "value",
    "multipart_id": "value",
    "part_number": "value",
    "target_folder": "value",
    "total_part": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth UploadData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  multipart_id
    string    分段上传任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "multipart_id": "0000017B09C208EA40127EA8AE05F327"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
