# CountSnapshotsGroup

查询快照一致性组个数。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshot-groups/count`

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
  --name
    optional    string    query    **参数解释**
    快照一致性组的名称。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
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

执行 `hcloud EVS CountSnapshotsGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CountSnapshotsGroup --skeleton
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
    "name": "value",
    "status": "value",
    "tag_key": "value",
    "tags": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS CountSnapshotsGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**
    资源的数量。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100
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
