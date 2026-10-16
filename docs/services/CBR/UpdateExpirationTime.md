# UpdateExpirationTime

变更指定存储库备份过期时间

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/vaults/{{vault_id}}/update-backup-expiration-time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID，默认取值不涉及。
    [获取方法请参见"[获取存储库ID](https://support.huaweicloud.com/api-cbr/ListVault.html)"。](tag:hws)
    [获取方法请参见"[获取存储库ID](https://support.huaweicloud.com/intl/zh-cn/api-cbr/ListVault.html)"。](tag:hws_hk)
  --expect_expiration_date
    required    string    body    预期过期日期，格式：YYYY-MM-DD。
  --time_zone
    required    string    body    用户所在时区，格式形如 UTC+08:00
```

## 请求示例

```bash
hcloud CBR UpdateExpirationTime --cli-profile=profileName --project_id=value --vault_id=value --expect_expiration_date=value --time_zone=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  affected_backups_count
    integer    成功修改过期时间的备份数量。
  new_expiration_day
    string    修改后的备份过期时间，格式：YYYY-MM-DD。
  operation_log_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "affected_backups_count": 30,
  "new_expiration_day": "2026-01-30",
  "operation_log_id": "8985df6c-7ba6-46db-abdb-2c6613326b91"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
