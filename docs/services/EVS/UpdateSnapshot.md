# UpdateSnapshot

更新云硬盘快照。支持企业项目授权功能。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cloudsnapshots/{{snapshot_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    快照ID
  --snapshot.description
    optional    string    body    云硬盘快照描述。最大支持255个字节。
  --snapshot.name
    optional    string    body    云硬盘快照名称。最大支持255个字节。
```

## 请求示例

```bash
hcloud EVS UpdateSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.id
    string    云硬盘快照ID。
  snapshot.status
    string    云硬盘快照状态。
  snapshot.name
    string    云硬盘快照名称。
  snapshot.description
    string    云硬盘快照描述信息。
  snapshot.created_at
    string    云硬盘快照创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.updated_at
    string    快照更新时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.metadata
    object    云硬盘快照的元数据信息。
  snapshot.volume_id
    string    快照所属的云硬盘ID。
  snapshot.size
    integer    云硬盘快照大小，单位为GB。
  snapshot.os-extended-snapshot-attributes:project_id
    string    预留属性。
  snapshot.os-extended-snapshot-attributes:progress
    string    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "created_at": "2013-02-25T03:56:53.081642",
    "description": "Daily backup",
    "id": "f9faf7df-fdc1-4093-9ef3-5cba06eef995",
    "metadata": {},
    "name": "snap-001",
    "size": 1,
    "status": "available",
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
