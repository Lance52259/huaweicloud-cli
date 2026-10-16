# TransferFilePre

文件预流转，在接收方接收文件前返回可用的文件路径，如果接收方不存在当前获取文件的同名文件，则不修改返回，否则返回新的可用的文件名。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/actions/pre-transfer-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_acc_code
    required    string    body    文件提取码。
  --file_code
    required    string    body    文件编码。
  --file_name
    required    string    body    待流转的文件名称，不包含完整路径。
  --user_name
    required    string    body    分享者或接收者的用户标识。
  --file_system_name
    optional    string    body    文件系统名称。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp TransferFilePre --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp TransferFilePre --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "file_acc_code": "value",
    "file_code": "value",
    "file_name": "value",
    "file_system_name": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp TransferFilePre --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_file_url
    string    待流转文件url。
  file_system_name
    string    文件系统名称。
  folder_name
    string    用户可自定义的文件夹名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
