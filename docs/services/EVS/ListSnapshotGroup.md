# ListSnapshotGroup

查询快照一致性组列表。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshot-groups/detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**
    快照一致性组的企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --id
    optional    string    query    **参数解释**
    指定的快照一致性组ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --limit
    optional    integer    query    **参数解释**
    返回结果个数限制。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --name
    optional    string    query    **参数解释**
    快照一致性组名称。
    **约束限制**
    最大支持255个字节。
    最小长度：0
    最大长度：255
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --offset
    optional    integer    query    **参数解释**
    偏移量。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --server_id
    optional    string    query    **参数解释**
    云服务器ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --sort_dir
    optional    string    query    **参数解释**
    返回结果按照降序或升序排列。
    **约束限制**
    不涉及。
    **取值范围**
    - desc：降序。
    - asc：升序。
    **默认取值**
    desc
  --sort_key
    optional    string    query    **参数解释**
    返回结果按该关键字排序。
    **约束限制**
    不涉及。
    **取值范围**
    - id：快照一致性组的ID。
    - status：快照一致性组的状态。
    - created_at：快照一致性组的创建时间。
    **默认取值**
    created_at
  --status
    optional    string    query    **参数解释**
    快照一致性组的状态。
    **约束限制**
    不涉及。
    **取值范围**
    - creating：创建中。
    - available：创建成功。
    - error：创建失败。
    - deleting: 删除中。
    - deleted：删除成功。
    - error_deleting：删除失败。
    **默认取值**
    不涉及。
  --tag_key
    optional    string    query    **参数解释**
    快照一致性组的标签的key。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --tags
    optional    string    query    **参数解释**
    快照一致性组的标签的key/value对，例如[{"key":"bbb","value":"bbb"}]。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS ListSnapshotGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListSnapshotGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "server_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tag_key": "value",
    "tags": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS ListSnapshotGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot_groups.[N].id
    string    **参数解释**
    快照一致性组的ID。
    **取值范围**
    不涉及。
  snapshot_groups.[N].project_id
    string    **参数解释**
    快照一致性组的项目ID。
    **取值范围**
    不涉及。
  snapshot_groups.[N].created_at
    string    **参数解释**
    快照一致性组的创建时间。
    **取值范围**
    不涉及。
  snapshot_groups.[N].status
    string    **参数解释**
    快照一致性组的状态。
    **取值范围**
    - creating：创建中。
    - available：创建成功。
    - error：创建失败。
    - deleting: 删除中。
    - deleted：删除成功。
    - error_deleting：删除失败。
  snapshot_groups.[N].updated_at
    string    **参数解释**
    快照一致性组的更新时间。
    **取值范围**
    不涉及。
  snapshot_groups.[N].name
    string    **参数解释**
    快照一致性组的名称。
    **取值范围**
    不涉及。
  snapshot_groups.[N].description
    string    **参数解释**
    快照一致性组的描述。
    **取值范围**
    不涉及。
  snapshot_groups.[N].enterprise_project_id
    string    **参数解释**
    快照一致性组的企业项目id。
    **取值范围**
    不涉及。
  snapshot_groups.[N].tags.{*}
    string    **参数解释**
    快照一致性组的标签。
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **取值范围**
    不涉及。
  snapshot_groups.[N].server_id
    string    **参数解释**
    云服务器id。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot_groups": [
    {
      "created_at": "2025-04-10T09:40:12.204112",
      "description": "test",
      "enterprise_project_id": "testEpId",
      "id": "82700157-fa53-46bf-a51f-255624275cbe",
      "name": "testSnapshotGroup",
      "project_id": "dae4ff26f73b4b3395a0f650a979beae",
      "status": "available",
      "tags": {
        "key1": "value1",
        "key2": "value2",
        "key3": "value3"
      },
      "updated_at": "2025-04-10T09:40:12.607112"
    }
  ]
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
