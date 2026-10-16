# ShowAutoCreatePolicy

该接口用于查询自动创建快照策略。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定需查询自动创建快照策略的集群ID。
```

## 请求示例

```bash
hcloud CSS ShowAutoCreatePolicy/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keepday
    integer    快照保留的天数。
  period
    string    每天快照创建时刻。
  frequency
    string    自动创建快照的执行频次。
  prefix
    string    快照命名前缀，需要用户自己手动输入。
  bucket
    string    快照存放的OBS桶的桶名。
  basePath
    string    快照在OBS桶中的存放路径。
  agency
    string    访问OBS桶用到的委托。
  enable
    string    是否开启自动创建快照策略。
    - true：表示开启自动创建快照策略。
    - false：表示关闭自动创建快照策略。
  indices
    string    需要备份的索引名。
  snapshotCmkId
    string    快照ID。
  maxSnapshotBytesPerSeconds
    string    配置每个节点的最大备份速率（每秒），即当备份的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际备份速率不一定能达到该值，会受OBS、磁盘等影响。
  maxRestoreBytesPerSeconds
    string    配置每个节点的最大恢复速率（每秒），即当恢复的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际恢复速率不一定能达到该值，会受OBS、磁盘等影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": "usearch",
  "basePath": "css_repository/tests",
  "bucket": "es-backup",
  "enable": "true",
  "keepday": 2,
  "period": "16:00 GMT+08:00",
  "prefix": "snapshot"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
