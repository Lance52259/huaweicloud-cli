# UpdateSnapshotSetting

该接口用于修改集群快照的基础配置，可修改OBS桶和IAM委托。

可以使用该接口开启快照功能。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待操作的集群ID。
  --agency
    required    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  --bucket
    required    string    body    备份使用的OBS桶的桶名。
  --base_path
    optional    string    body    快照在OBS桶中的存放路径。
  --delete_auto
    optional    string    body    表示关闭自动创建快照策略时，是否需要清除所有自动创建的快照。
  --enable
    optional    string    body    是否开启自动创建快照策略。
  --frequency
    optional    string    body    自动创建快照的执行频次。
  --indices
    optional    string    body    需要备份的索引名。
  --keepday
    optional    integer    body    自定义设置快照保留的个数。系统在半点时刻会自动删除超过保留个数的快照。过期删除策略只针对与当前自动创建快照策略相同执行频次的自动快照。
  --max_restore_bytes_per_seconds
    optional    string    body    配置每个节点的最大恢复速率（每秒），即当恢复的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际恢复速率不一定能达到该值，会受OBS、磁盘等影响。
  --max_snapshot_bytes_per_seconds
    optional    string    body    配置每个节点的最大备份速率（每秒），即当备份的速率超过该值时会被限流，避免速率太大导致资源占用过高，影响系统稳定性。实际备份速率不一定能达到该值，会受OBS、磁盘等影响。
  --period
    optional    string    body    每天创建快照的时刻。
  --prefix
    optional    string    body    自动创建快照的名称前缀，需要用户自己手动输入。
```

## 请求示例

1. 执行 `hcloud CSS UpdateSnapshotSetting/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateSnapshotSetting/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": "value",
    "base_path": "value",
    "bucket": "value",
    "delete_auto": "value",
    "enable": "value",
    "frequency": "value",
    "indices": "value",
    "keepday": 1,
    "max_restore_bytes_per_seconds": "value",
    "max_snapshot_bytes_per_seconds": "value",
    "period": "value",
    "prefix": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateSnapshotSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
