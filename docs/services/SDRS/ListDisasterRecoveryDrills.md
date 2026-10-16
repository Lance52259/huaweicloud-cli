# ListDisasterRecoveryDrills

查询指定保护组下的所有容灾演练列表，当未指定保护组时查询当前租户下的所有容灾演练列表。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/disaster-recovery-drills`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --drill_vpc_id
    optional    string    query    演练虚拟私有云ID。
  --limit
    optional    integer    query    每次请求返回结果个数限制，取值范围为[0,1000]的正整数，默认值为1000。
  --name
    optional    string    query    容灾演练的名称。支持模糊查询。
  --offset
    optional    integer    query    每次请求开始的下标，即偏移量，默认值为0。offset必须为数字，不能为负数。
  --server_group_id
    optional    string    query    保护组的ID。
  --status
    optional    string    query    容灾演练的状态。
```

## 请求示例

1. 执行 `hcloud SDRS ListDisasterRecoveryDrills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListDisasterRecoveryDrills --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "drill_vpc_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "server_group_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud SDRS ListDisasterRecoveryDrills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery_drills.[N].id
    string    容灾演练的ID。
  disaster_recovery_drills.[N].name
    string    容灾演练的名称。
  disaster_recovery_drills.[N].status
    string    容灾演练的状态。
  disaster_recovery_drills.[N].drill_vpc_id
    string    演练虚拟私有云id。
  disaster_recovery_drills.[N].created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  disaster_recovery_drills.[N].updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  disaster_recovery_drills.[N].server_group_id
    string    保护组的ID。
  disaster_recovery_drills.[N].drill_servers.[N].protected_instance
    string    演练云服务器对应的保护实例ID。
  disaster_recovery_drills.[N].drill_servers.[N].drill_server_id
    string    演练云服务器ID。
  count
    integer    列表中包含的容灾演练个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "disaster_recovery_drills": [
    {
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
      "name": "dr_drill_test",
      "server_group_id": "c2aee29a-2959-4d01-9755-01cc76a4d17d",
      "status": "available",
      "updated_at": "2018-07-18 09:41:14.677"
    },
    {
      "created_at": "2018-07-17 22:38:21.111",
      "drill_servers": [],
      "drill_vpc_id": "ac784bd6-a79c-4def-9ff8-dc87940d5335",
      "id": "f96ac55f-35dd-4cc3-ba61-36c168900c99",
      "name": "drill_test",
      "server_group_id": "3a60f45d-cf5b-49f1-a05e-ddee78cb6eef",
      "status": "available",
      "updated_at": "2018-07-17 22:47:54.845"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
