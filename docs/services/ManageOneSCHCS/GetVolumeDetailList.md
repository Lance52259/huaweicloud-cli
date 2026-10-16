# GetVolumeDetailList

查询云硬盘详情列表


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcevs/volumes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --az_id
    optional    string    body    可用分区的ID。
  --datastore_list.[N]
    optional    array<string>    body    数据存储列表。
  --id
    optional    string    body    云硬盘的ID。
  --limit
    optional    string    body    查询返回云硬盘的数量限制，不小于1，并且不大于100。
  --name
    optional    string    body    云硬盘的名称，支持模糊搜索。
  --search_user_id
    optional    string    body    云硬盘所属VDC业务员的ID。
  --start
    optional    string    body    分页查询的起始位置，有效值为云硬盘ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS GetVolumeDetailList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetVolumeDetailList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "az_id": "value",
    "cloud_infra_id": "value",
    "datastore_list": [
      {}
    ],
    "id": "value",
    "limit": "value",
    "name": "value",
    "search_user_id": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS GetVolumeDetailList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "volumes": [
    {
      "attachments": [
        {
          "cluster_urn": "xx",
          "server_id": "111111",
          "server_name": "ecs-001",
          "server_status": "running"
        }
      ],
      "az_id": "4616189618054758401",
      "az_name": "az01",
      "created_at": "2014-03-07 15:51:43",
      "expired_at": "2014-03-07 15:51:43",
      "id": "cdfec13e-93e7-470f-98f7-330e9aecb2e2",
      "name": "0000",
      "project_id": "1111111111111",
      "size": 1,
      "status": "USE",
      "type": "normal",
      "user_id": "25217807164b4bdcb32f129d73dd2e72"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
