# DeleteGaussMySqlBackup

删除手动备份。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/backups/{{backup_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --backup_id
    required    string    path    备份文件ID。
    
    获取方法参见[查询备份列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlBackupList.html)。
```

## 请求示例

```bash
hcloud GaussDB DeleteGaussMySqlBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_id
    string    备份ID。
  backup_name
    string    备份名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_id": "b1182ccdda034f2b9535f3dca5c47e71br07",
  "backup_name": "backup-f3c1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
