# CreateSnapshotPolicy

该接口用于设置快照策略。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/snapshot-policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CreateSnapshotPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateSnapshotPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_backup": true,
    "backup_param": "string",
    "backup_strategies": [
      {
        "backup_database": "string",
        "backup_level": "string",
        "backup_schema_list": "string",
        "backup_strategy": "string",
        "backup_table_list": "string",
        "backup_type": "full",
        "next_fire_time": "string",
        "policy_id": "string",
        "policy_name": "string",
        "time_zone_offset": 0,
        "update_time": "string"
      }
    ],
    "device_name": "string",
    "keep_day": 3,
    "server_ips": [
      {}
    ],
    "server_port": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS CreateSnapshotPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
