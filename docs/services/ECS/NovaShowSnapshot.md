# NovaShowSnapshot

查询单独卷快照信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-snapshots/{{snapshot_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    卷快照ID。
```

## 请求示例

```bash
hcloud ECS NovaShowSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.createdAt
    string    卷快照创建时间。
  snapshot.displayDescription
    string    卷快照描述信息。
  snapshot.displayName
    string    卷快照名称。
  snapshot.id
    string    卷快照ID，UUID格式。
  snapshot.size
    integer    卷快照大小。
  snapshot.status
    string    卷快照的状态。
  snapshot.volumeId
    string    快照所属的卷。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "createdAt": "2016-05-20T16:54:14.981520",
    "displayDescription": null,
    "displayName": "test",
    "id": "b836dc3d-4e10-4ea4-a34c-8f6b0460a583",
    "size": 1,
    "status": "creating",
    "volumeId": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
