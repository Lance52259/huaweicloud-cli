# RestoreMetadata

元数据恢复

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups/metadata-recovery`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例 ID。
  --target.data_nodes.[N]
    required    array<string>    body    metadata恢复目标dn。
  --target.instance_id
    required    string    body    实例id。
  --source.backup_id
    optional    string    body    备份id。
  --source.restore_time
    optional    number    body    恢复时间。
```

## 请求示例

1. 执行 `hcloud DDM RestoreMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM RestoreMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source": {
      "backup_id": "value",
      "restore_time": 1
    },
    "target": {
      "data_nodes": [
        {}
      ],
      "instance_id": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM RestoreMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**：
    
    工作流ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "0b063c71-364f-4012-95c9-576dfedf350"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
