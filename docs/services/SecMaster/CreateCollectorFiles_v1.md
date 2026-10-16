# CreateCollectorFiles

安装采集通道文件

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --file
    optional    file    formData    采集通道文件
```

## 请求示例

1. 执行 `hcloud SecMaster CreateCollectorFiles/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateCollectorFiles/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateCollectorFiles/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  field_id
    string    UUID
  file_name
    string    文件名称
  path
    string    文件路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_name": "client.jks",
  "path": "/opt/cloud/logstash/config/files/certificate/8d8d390d-b876-4a07-b282-b2edb24e9bf9.jks"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
