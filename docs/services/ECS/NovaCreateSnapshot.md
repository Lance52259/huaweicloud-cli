# NovaCreateSnapshot

创建卷快照。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-snapshots`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot.volume_id
    required    string    body    卷ID。
  --snapshot.display_description
    optional    string    body    快照的描述。
  --snapshot.display_name
    optional    string    body    云硬盘快照名称。
    
    最大支持255个字节。 
    
    > 说明：
    
    - 通过VBS对云硬盘创建备份时，同时会创建以autobk_snapshot_为名称前缀的快照，云硬盘控制台对此类快照会有操作限制。因此，建议您不要创建以autobk_snapshot_为名称前缀的快照，避免影响快照的正常使用。
  --snapshot.force
    optional    boolean    body    是否执行强制创建。force为true时，支持卷在in-use状态时创建快照。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateSnapshot --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snapshot": {
      "display_description": "test",
      "display_name": "test",
      "force": false,
      "volume_id": "ba5730ea-8621-4ae8-b702-ff0ffc12c209"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
