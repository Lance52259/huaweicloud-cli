# ListAuditLog

查询审计日志转储执行记录。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/audit-log-records`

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
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListAuditLog --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  records.[N].executor_time
    string    **参数解释**：
    执行时间。
    **取值范围**：
    不涉及。
  records.[N].begin_time
    string    **参数解释**：
    开始时间。
    **取值范围**：
    不涉及。
  records.[N].end_time
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
  records.[N].bucket_name
    string    **参数解释**：
    桶名。
    **取值范围**：
    不涉及。
  records.[N].location_prefix
    string    **参数解释**：
    前缀。
    **取值范围**：
    不涉及。
  records.[N].result
    string    **参数解释**：
    结果。
    **取值范围**：
    不涉及。
  records.[N].failed_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  count
    integer    **参数解释**：
    总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "a07cb2f7-b17e-4d95-923b-a33d0c884d37",
  "count": 1,
  "records": [
    {
      "begin_time": "2022-10-31T09:09:55",
      "bucket_name": "testbucket",
      "cluster_id": "a07cb2f7-b17e-4d95-923b-a33d0c884d37",
      "end_time": "2022-10-31T09:19:55",
      "executor_time": "2022-10-31T09:11:31",
      "location_prefix": "test",
      "result": "RUNNING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
