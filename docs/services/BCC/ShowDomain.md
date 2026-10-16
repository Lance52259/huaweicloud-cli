# ShowDomain

查询BCC开启情况

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
```

## 请求示例

```bash
hcloud BCC ShowDomain --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    是否完成启用
  data_sync_finished
    boolean    数据是否同步完成
  data_sync_percent
    integer    数据同步进度百分比，只有data_sync_finished为false时才有值
  resource_level_created
    boolean    是否创建资源等级
  backup_compliance_rule_created
    boolean    是否创建合规规则
  backup_compliance_rule_bound
    boolean    是否绑定合规规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_compliance_rule_bound": true,
  "backup_compliance_rule_created": true,
  "data_sync_finished": false,
  "data_sync_percent": 50,
  "enabled": true,
  "resource_level_created": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
