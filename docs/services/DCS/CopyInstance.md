# CopyInstance

备份指定的缓存实例。
> 只有主备和集群类型的缓存实例支持备份恢复操作，单机实例不支持备份恢复操作。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --backup_format
    optional    string    body    备份缓存实例的格式。
  --remark
    optional    string    body    备份缓存实例的备注信息。
```

## 请求示例

```bash
hcloud DCS CopyInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_id
    string    备份记录ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_id": "548ceeff-2cbb-47ab-9a1c-7b085a8c08d7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
