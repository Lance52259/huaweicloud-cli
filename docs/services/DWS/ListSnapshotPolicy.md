# ListSnapshotPolicy

查询快照策略。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/snapshot-policies`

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
hcloud DWS ListSnapshotPolicy --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keep_day
    integer    **参数解释**：
    保留天数。
    **取值范围**：
    大于等于0。
  backup_strategies.[N].policy_id
    string    **参数解释**：
    策略ID。
    **取值范围**：
    不涉及。
  backup_strategies.[N].policy_name
    string    **参数解释**：
    策略名称。
    **取值范围**：
    不涉及。
  backup_strategies.[N].backup_strategy
    string    **参数解释**：
    执行策略，一般为crontab表达式。
    **取值范围**：
    不涉及。
  backup_strategies.[N].backup_type
    string    **参数解释**：
    备份类型。
    **取值范围**：
    - full: 全量。
    - increment: 增量。
  backup_strategies.[N].backup_level
    string    **参数解释**：
    备份级别。
    **取值范围**：
    不涉及。
  backup_strategies.[N].next_fire_time
    string    **参数解释**：
    下次触发时间（预估，与其它任务冲突时不执行）。
    **取值范围**：
    不涉及。
  backup_strategies.[N].update_time
    string    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  backup_strategies.[N].time_zone_offset
    integer    **参数解释**：
    时区偏移量（相比UTC时间）。
    **取值范围**：
    0~23
  backup_strategies.[N].backup_database
    string    **参数解释**：
    备份的数据库。
    **取值范围**：
    不涉及。
  backup_strategies.[N].backup_schema_list
    string    **参数解释**：
    备份的数据库模式列表。
    **取值范围**：
    不涉及。
  backup_strategies.[N].backup_table_list
    string    **参数解释**：
    备份的数据库表列表。
    **取值范围**：
    不涉及。
  device_name
    string    **参数解释**：
    备份设备，一般为OBS。
    **取值范围**：
    不涉及。
  server_ips.[N]
    array<string>    **参数解释**：
    服务IP。
    **取值范围**：
    不涉及。
  server_port
    string    **参数解释**：
    服务端口。
    **取值范围**：
    不涉及。
  backup_param
    string    **参数解释**：
    备份参数。
    **取值范围**：
    不涉及。
  auto_backup
    boolean    **参数解释**：
    自动备份开关状态。
    **取值范围**：
    true：已开启自动备份选项；
    false：已关闭自动备份选项；
  backup_strategy_cluster_type_limit_num
    integer    **参数解释**：
    此策略下集群级快照最大数量。
    **取值范围**：
    大于等于0。
  backup_strategy_schema_type_limit_num
    integer    **参数解释**：
    此策略下schema级快照最大数量。
    **取值范围**：
    大于等于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_backup": true,
  "backup_param": null,
  "backup_strategies": [
    {
      "backup_level": "cluster",
      "backup_strategy": "0 0 2 ? * 1",
      "backup_type": "full",
      "next_fire_time": "1747533600000",
      "policy_id": "3b5464ad-74a5-42cc-9667-76122839109a",
      "policy_name": "apie-default-full-strategy",
      "time_zone_offset": 0,
      "update_time": "2025-05-11T10:06:16"
    },
    {
      "backup_level": "cluster",
      "backup_strategy": "0 7 2/8 ? * 2,3,4,5,6,7",
      "backup_type": "increment",
      "next_fire_time": "1747015620000",
      "policy_id": "ceaeaf07-d600-494c-86d7-caa0fbf0858a",
      "policy_name": "apie-default-increment-strategy",
      "time_zone_offset": 0,
      "update_time": "2025-05-11T10:06:16"
    }
  ],
  "backup_strategy_cluster_type_limit_num": 10,
  "backup_strategy_schema_type_limit_num": 50,
  "device_name": "OBS",
  "keep_day": 3,
  "server_ips": null,
  "server_port": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
