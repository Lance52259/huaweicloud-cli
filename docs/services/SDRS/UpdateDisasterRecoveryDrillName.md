# UpdateDisasterRecoveryDrillName

更新容灾演练的名称。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/disaster-recovery-drills/{{disaster_recovery_drill_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_drill_id
    required    string    path    容灾演练的ID。
  --disaster_recovery_drill.name
    required    string    body    容灾演练的名称。最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
```

## 请求示例

```bash
hcloud SDRS UpdateDisasterRecoveryDrillName --cli-profile=profileName --project_id=value --disaster_recovery_drill_id=value --disaster_recovery_drill.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery_drill.id
    string    容灾演练的ID。
  disaster_recovery_drill.name
    string    容灾演练的名称。
  disaster_recovery_drill.status
    string    容灾演练的状态。
  disaster_recovery_drill.drill_vpc_id
    string    演练虚拟私有云id。
  disaster_recovery_drill.created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  disaster_recovery_drill.updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  disaster_recovery_drill.server_group_id
    string    保护组的ID。
  disaster_recovery_drill.drill_servers.[N].protected_instance
    string    演练云服务器对应的保护实例ID。
  disaster_recovery_drill.drill_servers.[N].drill_server_id
    string    演练云服务器ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery_drill": {
    "created_at": "2018-07-18 06:41:58.681",
    "drill_servers": [
      {
        "drill_server_id": "9de0439a-4ee4-4199-919a-44afd20952dc",
        "protected_instance": "d08ca8d7-a784-41ae-b32a-c592943f5dfc"
      },
      {
        "drill_server_id": "3eaa1c70-9719-4eb5-b577-cb92ddbffd03",
        "protected_instance": "ea308e8b-043c-4fc6-a53c-856eae137b13"
      }
    ],
    "drill_vpc_id": "7881f1d2-1f41-419c-873a-14ac620bc46e",
    "id": "e472d26f-9624-42fb-8bfc-717d4714c225",
    "name": "dr_drill_name",
    "server_group_id": "c2aee29a-2959-4d01-9755-01cc76a4d17d",
    "status": "available",
    "updated_at": "2018-07-18 00:41:14.677"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
