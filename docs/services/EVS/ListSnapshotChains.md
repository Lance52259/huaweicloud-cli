# ListSnapshotChains

查询快照链的列表。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshot-chains`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**
    快照链的类型。
    **约束限制**
    不涉及。
    **取值范围**
    当前快照链支持"standard"、"backup"和"server_backup"三种类型。
    **默认取值**
    不涉及。
  --id
    optional    string    query    **参数解释**
    快照链ID。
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
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
    **默认取值**
    不涉及。
  --marker
    optional    string    query    **参数解释**
    分页查询的起始资源ID，取值为上一页最后一条查询记录的资源ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --volume_id
    optional    string    query    **参数解释**
    快照链所属的云硬盘ID。
    可通过[查询所有云硬盘详情](evs_04_2006.xml)获取云硬盘ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS ListSnapshotChains --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListSnapshotChains --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "volume_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS ListSnapshotChains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot_chains.[N].id
    string    **参数解释**
    快照链ID。
    **取值范围**
    不涉及。
  snapshot_chains.[N].availability_zone
    string    **参数解释**
    快照链所属云硬盘的可用区。
    **取值范围**
    不涉及。
  snapshot_chains.[N].snapshot_count
    integer    **参数解释**
    快照链上的快照个数。
    **取值范围**
    大于等于0。
  snapshot_chains.[N].capacity
    number    **参数解释**
    快照链的大小。
    **取值范围**
    大于等于0。
  snapshot_chains.[N].project_id
    string    **参数解释**
    项目ID。
    **取值范围**
    不涉及。
  snapshot_chains.[N].volume_id
    string    **参数解释**
    快照链所属的云硬盘ID。
    **取值范围**
    不涉及。
  snapshot_chains.[N].category
    string    **参数解释**
    快照链的类型。
    **取值范围**
    当前快照链支持"standard"、"standard_copy"两种类型。
  snapshot_chains.[N].created_at
    string    **参数解释**
    创建时间。
    **取值范围**
    不涉及。
  snapshot_chains.[N].updated_at
    string    **参数解释**
    更新时间。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot_chains": [
    {
      "availability_zone": "cn-southwest-242a",
      "capacity": 0,
      "category": "standard",
      "created_at": "2023-10-25T08:56:26.087002",
      "id": "e97f57fe-767b-46c6-ac1b-10b77e491406",
      "project_id": "fb640396c4344e4f96057fab643fe5b5",
      "snapshot_count": 1,
      "updated_at": "2023-10-25T08:56:26.758003",
      "volume_id": "7c40f5ae-2b26-4922-b586-3d41af4822f1"
    },
    {
      "capacity": 1,
      "category": "standard",
      "created_at": "2023-08-15T13:17:59.061000",
      "id": "5b798ddd-872b-4823-ab45-a02733ed62cb",
      "project_id": "fb640396c4344e4f96057fab643fe5b5",
      "snapshot_count": 1,
      "updated_at": "2023-08-15T13:17:59.065000",
      "volume_id": "92fea069-6073-4784-a7e8-7a1a4caf9c70"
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
