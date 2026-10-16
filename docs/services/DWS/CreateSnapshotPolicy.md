# CreateSnapshotPolicy

该接口用于设置快照策略。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/snapshot-policies`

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
  --auto_backup
    optional    boolean    body    **参数解释**：
    是否自动备份。
    **取值范围**：
    不涉及。
  --backup_param
    optional    string    body    **参数解释**：
    NBU备份参数。备份介质为NBU时该字段必选。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].backup_database
    optional    string    body    **参数解释**：
    备份的数据库。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].backup_level
    optional    string    body    **参数解释**：
    备份级别。
    **取值范围**：
    cluster：集群级。
    schema：模式级。
    table：表级。
  --backup_strategies.[N].backup_schema_list
    optional    string    body    **参数解释**：
    备份的数据库模式列表。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].backup_strategy
    optional    string    body    **参数解释**：
    执行策略。添加备份策略时为必选字段。符合Cron表达式格式。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].backup_table_list
    optional    string    body    **参数解释**：
    备份的数据库表列表。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].backup_type
    optional    string    body    **参数解释**：
    备份类型。
    **取值范围**：
    full：全量。
    increment：增量。
  --backup_strategies.[N].next_fire_time
    optional    string    body    **参数解释**：
    下一次触发时间。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].policy_id
    optional    string    body    **参数解释**：
    策略ID。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].policy_name
    optional    string    body    **参数解释**：
    策略名称。添加备份策略时为必选字段。策略名称在4位到92位之间，必须以字母开头，不区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他特殊字符，并且名称唯一。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].time_zone_offset
    optional    integer    body    **参数解释**：
    时区偏移量。
    **取值范围**：
    不涉及。
  --backup_strategies.[N].update_time
    optional    string    body    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  --device_name
    optional    string    body    **参数解释**：
    备份设备。支持OBS、NBU和NFS。
    **取值范围**：
    不涉及。
  --keep_day
    optional    integer    body    **参数解释**：
    保留天数。
    **取值范围**：
    输入值必须在1-31之间。
  --server_ips.[N]
    optional    array<string>    body    **参数解释**：
    备份介质服务IP。备份介质为NBU和NFS时该字段必填。备份介质为NBU时表示NBU服务器地址，备份介质为NFS时表示NFS服务器地址。
    **取值范围**：
    不涉及。
  --server_port
    optional    string    body    **参数解释**：
    NBU备份介质端口。备份介质为NBU时该字段必填。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS CreateSnapshotPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateSnapshotPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_backup": true,
    "backup_param": "value",
    "backup_strategies": [
      {
        "backup_database": "value",
        "backup_level": "value",
        "backup_schema_list": "value",
        "backup_strategy": "value",
        "backup_table_list": "value",
        "backup_type": "value",
        "next_fire_time": "value",
        "policy_id": "value",
        "policy_name": "value",
        "time_zone_offset": 1,
        "update_time": "value"
      }
    ],
    "device_name": "value",
    "keep_day": 1,
    "server_ips": [
      {}
    ],
    "server_port": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateSnapshotPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
