# ListSyncRecords

查询身份源同步记录。
**约束限制**：
该功能在页面默认未开放给所有用户，当特性开启且有同步记录时查询才有结果。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/sync-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    1000
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListSyncRecords --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    同步记录条数。
    **取值范围**：
    大于等于0的整数。
  sync_records.[N].id
    string    **参数解释**：
    记录ID。
    **取值范围**：
    不涉及。
  sync_records.[N].identity_source_id
    string    **参数解释**：
    身份源ID。
    **取值范围**：
    不涉及。
  sync_records.[N].identity_source_type
    string    **参数解释**：
    身份源类型。
    **取值范围**：
    - ldap：目录服务数据源。
    - oneaccess：聚合型数据源
  sync_records.[N].start_time
    integer    **参数解释**：
    任务开始时间。
    **取值范围**：
    不涉及。
  sync_records.[N].end_time
    integer    **参数解释**：
    任务结束时间。
    **取值范围**：
    不涉及。
  sync_records.[N].add_count
    integer    **参数解释**：
    添加记录数。
    **取值范围**：
    大于等于0。
  sync_records.[N].update_count
    integer    **参数解释**：
    更新记录数。
    **取值范围**：
    大于等于0。
  sync_records.[N].delete_count
    integer    **参数解释**：
    删除记录数。
    **取值范围**：
    大于等于0。
  sync_records.[N].failed_count
    integer    **参数解释**：
    失败记录数。
    **取值范围**：
    大于等于0。
  sync_records.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - RUNNING：运行中。
    - FINISHED：已完成。
    - FAILED：失败。
  sync_records.[N].fail_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "sync_records": [
    {
      "add_count": 3,
      "delete_count": 0,
      "end_time": 1747637723055,
      "fail_reason": null,
      "failed_count": 0,
      "id": "05cea375-4b7a-4ebd-a2dc-035043dec3d3",
      "identity_source_id": "79d6458e-85ee-4f8b-9cfb-2349de8a5132",
      "identity_source_type": "ldap",
      "start_time": 1747637723055,
      "status": "FINISHED",
      "update_count": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
