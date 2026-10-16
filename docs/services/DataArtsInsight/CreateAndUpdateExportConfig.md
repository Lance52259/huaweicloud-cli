# CreateAndUpdateExportConfig

配置导出参数

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/exports/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --max_storage_days
    required    integer    body    导出文件在OBS的最大存储时间
  --obs_bucket_name
    required    string    body    OBS桶名
  --obs_endpoint
    required    string    body    OBS终端节点
  --obs_path_prefix
    required    string    body    OBS前缀路径
  --service_type
    required    string    body    服务类型
```

## 请求示例

1. 执行 `hcloud DataArtsInsight CreateAndUpdateExportConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight CreateAndUpdateExportConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "max_storage_days": 1,
    "obs_bucket_name": "value",
    "obs_endpoint": "value",
    "obs_path_prefix": "value",
    "service_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight CreateAndUpdateExportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
