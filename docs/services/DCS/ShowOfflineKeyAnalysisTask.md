# ShowOfflineKeyAnalysisTask

查询离线全量key分析详情。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/offline/key-analysis/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过DCS控制台进入实例详情界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_id
    required    string    path    **参数解释**：
    任务ID。可通过DCS控制台进入离线全量key分析界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DCS ShowOfflineKeyAnalysisTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    任务执行记录ID（此ID对应“查询离线全量key分析详情”参数中的任务ID）。
    **取值范围**：
    不涉及。
  instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  node_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  backup_id
    string    **参数解释**：
    备份ID。
    **取值范围**：
    不涉及。
  group_name
    string    **参数解释**：
    分片名称。
    **取值范围**：
    不涉及。
  node_ip
    string    **参数解释**：
    节点ipv4地址。
    **取值范围**：
    不涉及。
  node_ipv6
    string    **参数解释**：
    节点ipv6地址。
    **取值范围**：
    不涉及。
  node_type
    string    **参数解释**：
    节点类型。
    **取值范围**：
    master：主节点
    slave：从节点
  analysis_type
    string    **参数解释**：
    分析类型。
    **取值范围**：
    new_backup：新建备份并分析。
    old_backup：历史备份文件分析。
  started_at
    string    **参数解释**：
    分析任务开始时间。
    **取值范围**：
    不涉及。
  finished_at
    string    **参数解释**：
    分析任务结束时间。
    **取值范围**：
    不涉及。
  largest_key_prefixes.[N].key_prefix
    string    **参数解释**：
    前缀名称。
    **取值范围**：
    不涉及。
  largest_key_prefixes.[N].type
    string    **参数解释**：
    Key的数据类型。
    **取值范围**：
    string
    list
    set
    zset
    hash
  largest_key_prefixes.[N].bytes
    integer    **参数解释**：
    Key的大小，单位：Bytes。
    **取值范围**：
    不涉及。
  largest_key_prefixes.[N].num
    integer    **参数解释**：
    相同前缀key的数量。
    **取值范围**：
    不涉及。
  largest_keys.[N].key
    string    **参数解释**：
    Key名称。
    **取值范围**：
    不涉及。
  largest_keys.[N].type
    string    **参数解释**：
    Key的数据类型。
    **取值范围**：
    string
    list
    set
    zset
    hash
  largest_keys.[N].bytes
    integer    **参数解释**：
    Key的大小，单位：Bytes。
    **取值范围**：
    不涉及。
  largest_keys.[N].num_of_elem
    integer    **参数解释**：
    元素数量或元素大小（String类型为元素大小，单位：Bytes。非String类型为元素数量）。
    **取值范围**：
    不涉及。
  total_bytes
    integer    **参数解释**：
    Key的总大小，单位：Bytes。
    **取值范围**：
    不涉及。
  total_num
    integer    **参数解释**：
    Key的总数。
    **取值范围**：
    不涉及。
  type_bytes.[N].type
    string    **参数解释**：
    Key的数据类型。
    **取值范围**：
    string
    list
    set
    zset
    hash
  type_bytes.[N].bytes
    integer    **参数解释**：
    每种数据类型Key的总大小，单位：Bytes。
    **取值范围**：
    不涉及。
  type_num.[N].type
    string    **参数解释**：
    Key的数据类型。
    **取值范围**：
    string
    list
    set
    zset
    hash
  type_num.[N].num
    integer    **参数解释**：
    Key类型的总数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "analysis_type": "new_backup",
  "finished_at": "2024-10-15T02:23:23.534Z",
  "group_name": "group-0",
  "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "largest_key_prefixes": [
    {
      "bytes": 300,
      "key_prefix": "dcs-bigkey",
      "num": 1,
      "type": "string"
    }
  ],
  "largest_keys": [
    {
      "bytes": 300,
      "key": "dcs-bigkey-test",
      "num_of_elem": 1,
      "type": "string"
    }
  ],
  "node_id": "ff80808191c06d650191c163c53d3b40",
  "node_ip": "10.10.0.0",
  "node_ipv6": "2407:c080:11f0:12c:7cc:d251:a5f2:80b6",
  "node_type": "master",
  "started_at": "2024-10-15T02:21:23.534Z",
  "total_bytes": 300,
  "total_num": 1,
  "type_bytes": [
    {
      "bytes": 300,
      "type": "string"
    }
  ],
  "type_num": [
    {
      "num": 1,
      "type": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4230",
  "error_msg": "Does not support offline key analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
