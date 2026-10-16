# ListBackupDownloadPolicy

查询备份下载策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups/download-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DDS ListBackupDownloadPolicy --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    备份下载策略id。
  action
    string    备份下载开关。open表示打开备份下载开关，允许外网下载。close表示关闭备份下载开关，不允许外网下载。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "open",
  "id": "43e4feaab48f11e89039fa163ebaa7e4br02"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
