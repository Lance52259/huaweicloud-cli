# ShowConfiguration

查询备份管理配置接口。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowConfiguration --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rate_limit
    integer    **参数解释**:
    备份限速。
    **取值范围**:
    0-1024
  prefetch_block
    integer    **参数解释**:
    增备预取页面个数。
    **取值范围**:
    1-8192
  file_split_size
    integer    **参数解释**:
    分片大小。
    **取值范围**:
    0-1024
  enable_standby_backup
    boolean    **参数解释**:
    启用备机备份标识。
    **取值范围**:
    不涉及。
  close_compression
    boolean    **参数解释**:
    是否关闭压缩。
    **取值范围**:
    true,false
  default_backup_media_type
    string    **参数解释**:
    默认备份介质。
    **取值范围**:
    - OBS 对象存储
  default_backup_method
    string    **参数解释**:
    默认备份方式。
    **取值范围**:
    - EBACKUP 快照备份
    - PHYSICAL_BACKUP 物理备份
  backup_parallel_degree
    integer    **参数解释**:
    备份并行参数。
    **取值范围**:
    1, 2, 4, 8
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_backup_media": "OBS",
  "default_backup_method": "PHYSICAL_BACKUP",
  "enable_compression": false,
  "enable_standby_backup": false,
  "filesplit_size": 4,
  "prefetch_block": 65,
  "rate_limit": 76
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
