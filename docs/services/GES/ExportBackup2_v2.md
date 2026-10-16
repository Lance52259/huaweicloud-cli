# ExportBackup2

导出备份

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/backups/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --backup_id
    required    string    body    备份ID
  --export_path
    required    string    body    导出路径
```

## 请求示例

```bash
hcloud GES ExportBackup2/v2 --cli-profile=profileName --project_id=value --graph_id=value --backup_id=value --export_path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8013",
  "error_msg": "parameter format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
