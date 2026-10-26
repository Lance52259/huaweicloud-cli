# UpdateSnapshotGroup

更新快照一致性组。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v5/{{project_id}}/snapshot-groups/{{snapshot_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_group_id
    required    string    path    **参数解释**
    快照一致性组ID。
    可通过[查询快照一致性组列表](ListSnapshotGroup.xml)接口获取快照一致性组ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group.description
    optional    string    body    **参数解释**
    快照一致性组描述。
    **约束限制**
    最大支持255个字节。
    **取值范围**
    最小长度：0
    最大长度：255
    **默认取值**
    不涉及。
  --snapshot_group.name
    optional    string    body    **参数解释**
    快照一致性组名称。
    **约束限制**
    最大支持255个字节。
    **取值范围**
    最小长度：0
    最大长度：255
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud EVS UpdateSnapshotGroup --cli-profile=profileName --project_id=value --snapshot_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot_group.id
    string    **参数解释**
    快照一致性组的ID。
    **取值范围**
    不涉及。
  snapshot_group.project_id
    string    **参数解释**
    快照一致性组的项目ID。
    **取值范围**
    不涉及。
  snapshot_group.created_at
    string    **参数解释**
    快照一致性组的创建时间。
    **取值范围**
    不涉及。
  snapshot_group.status
    string    **参数解释**
    快照一致性组的状态。
    **取值范围**
    - creating：创建中。
    - available：创建成功。
    - error：创建失败。
    - deleting: 删除中。
    - deleted：删除成功。
    - error_deleting：删除失败。
  snapshot_group.updated_at
    string    **参数解释**
    快照一致性组的更新时间。
    **取值范围**
    不涉及。
  snapshot_group.name
    string    **参数解释**
    快照一致性组的名称。
    **取值范围**
    不涉及。
  snapshot_group.description
    string    **参数解释**
    快照一致性组的描述。
    **取值范围**
    不涉及。
  snapshot_group.enterprise_project_id
    string    **参数解释**
    快照一致性组的企业项目id。
    **取值范围**
    不涉及。
  snapshot_group.tags.{*}
    string    **参数解释**
    快照一致性组的标签。
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **取值范围**
    不涉及。
  snapshot_group.server_id
    string    **参数解释**
    云服务器id。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot_group": {
    "created_at": "2024-02-17T02:58:48.583012",
    "description": "test_ssg_description",
    "enterprise_project_id": "0",
    "id": "5e0fc839-9a2f-4d45-8ae5-a54859083673",
    "name": "test_ssg_name",
    "project_id": "060576838600d5762f2dc000470eb164",
    "status": "available",
    "tags": {
      "this_is_test_key": "this_is_test_value"
    },
    "updated_at": "2024-02-17T02:58:48.736012"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "EVS.XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
