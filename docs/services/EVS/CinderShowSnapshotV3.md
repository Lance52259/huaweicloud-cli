# CinderShowSnapshotV3

查询单个云硬盘快照信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/snapshots/{{snapshot_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    快照ID。
```

## 请求示例

```bash
hcloud EVS CinderShowSnapshotV3 --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.id
    string    云硬盘快照ID。
  snapshot.name
    string    云硬盘快照名称。
    
    名称以autobk_snapshot_为前缀的快照是创建云硬盘备份时系统自动创建的，请不要进行“删除云硬盘快照”和“回滚快照到云硬盘”操作。
  snapshot.description
    string    云硬盘快照描述信息。
  snapshot.created_at
    string    云硬盘快照创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.update_at
    string    云硬盘快照更新时间
  snapshot.metadata.{*}
    string    云硬盘快照的元数据信息
  snapshot.volume_id
    string    快照所属的云硬盘ID。
  snapshot.size
    string    云硬盘快照大小，单位为GB。
  snapshot.status
    string    云硬盘快照的状态，具体请参见[云硬盘快照状态](https://support.huaweicloud.com/api-evs/evs_04_0041.html)。
  snapshot.os-extended-snapshot-attributes:progress
    string    预留属性。
  snapshot.os-extended-snapshot-attributes:project_id
    string    租户ID。租户ID就是项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "created_at": "2013-02-25t04:13:17.000000",
    "description": "daily backup",
    "id": "2bb856e1-b3d8-4432-a858-09e4ce939389",
    "metadata": {},
    "name": "snap-001",
    "os-extended-snapshot-attributes:progress": "100%",
    "os-extended-snapshot-attributes:project_id": "0c2eba2c5af04d3f9e9d0d410b371fde",
    "size": 1,
    "status": "available",
    "updated_at": null,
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
