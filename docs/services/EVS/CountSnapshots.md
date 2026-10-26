# CountSnapshots

查询快照个数。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshots/count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    **参数解释**
    快照对应的云硬盘所在的可用区。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释**
    快照的企业项目ID。
    
    关于企业项目ID的获取及企业项目特性的详细信息，请参考："[[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)](tag:hws)[[企业管理用户指南](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/zh-cn_topic_0123692049.html)](tag:hws_hk)"。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --id
    optional    string    query    **参数解释**
    快照ID。
    可通过[查询云硬盘快照详情列表](evs_04_2021.xml)接口获取云硬盘快照ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --name
    optional    string    query    **参数解释**
    快照名称。
    **约束限制**
    不涉及。
    **取值范围**
    最大支持64个字符。
    **默认取值**
    不涉及。
  --snapshot_chain_id
    optional    string    query    **参数解释**
    快照链ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_type
    optional    string    query    **参数解释**
    快照来源。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --status
    optional    string    query    **参数解释**
    快照状态。
    **约束限制**
    最大支持255个字符。
    **取值范围**
    [具体请参见[云硬盘快照状态](evs_04_0041.xml)。]
    **默认取值**
    不涉及。
  --tag_key
    optional    string    query    **参数解释**
    快照标签的key。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --tags
    optional    string    query    **参数解释**
    快照标签的key/value对，例如[{"key":"bbb","value":"bbb"}]。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --volume_id
    optional    string    query    **参数解释**
    快照对应的云硬盘ID。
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

执行 `hcloud EVS CountSnapshots --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CountSnapshots --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "name": "value",
    "snapshot_chain_id": "value",
    "snapshot_type": "value",
    "status": "value",
    "tag_key": "value",
    "tags": "value",
    "volume_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS CountSnapshots --cli-profile=profileName --cli-jsonInput=request.json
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
