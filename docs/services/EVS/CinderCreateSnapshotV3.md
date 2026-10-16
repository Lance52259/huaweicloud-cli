# CinderCreateSnapshotV3

创建云硬盘快照。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot.volume_id
    required    string    body    创建快照源云硬盘的ID。
    
    通过[查询所有云硬盘详情](https://support.huaweicloud.com/api-evs/evs_04_3033.html) 获取。
  --snapshot.description
    optional    string    body    云硬盘快照描述，可以为null。最大支持255个字节。
  --snapshot.force
    optional    boolean    body    强制创快照标示，默认为false。
    
    当force标记为false时，云硬盘处于挂载状态时，不能强制创建快照。
    当force标记为true时，即使云硬盘处于挂载状态时，仍可以创建快照
  --snapshot.metadata.{*}
    optional    string    body    云硬盘快照的元数据信息。
  --snapshot.name
    optional    string    body    云硬盘快照名称。最大支持255个字节。
    
    >说明：
    >对云硬盘创建备份时，同时会创建以autobk_snapshot_为名称前缀的快照，
    >云硬盘控制台对此类快照会有操作限制。因此建议不要创建以autobk_snapshot_为名称前缀的快照，
    >避免影响快照的正常使用。
```

## 请求示例

1. 执行 `hcloud EVS CinderCreateSnapshotV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderCreateSnapshotV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "snapshot": {
      "description": "value",
      "force": true,
      "metadata": {
        "{*}": "value"
      },
      "name": "value",
      "volume_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS CinderCreateSnapshotV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  snapshot.created_at
    string    云硬盘快照创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.description
    string    云硬盘快照描述信息。
  snapshot.id
    string    云硬盘快照ID。
  snapshot.metadata.{*}
    string    云硬盘快照的元数据信息。
    
    如果元数据中包含__system__enableActive字段，则表示该快照为云服务器创建备份时自动生成的快照。
  snapshot.name
    string    云硬盘快照名称
  snapshot.size
    integer    云硬盘快照大小，单位为GB。
  snapshot.status
    string    云硬盘快照状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  snapshot.update_at
    string    快照更新时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.volume_id
    string    快照所属的云硬盘ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "snapshot": {
    "created_at": "2013-02-25T03:56:53.081642",
    "description": "Daily backup",
    "id": "ffa9bc5e-1172-4021-acaf-cdcd78a9584d",
    "metadata": {},
    "name": "snap-001",
    "size": 1,
    "status": "creating",
    "updated_at": "2013-02-25T03:56:53.081642",
    "volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
