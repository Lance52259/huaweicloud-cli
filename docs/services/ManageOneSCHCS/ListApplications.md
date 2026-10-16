# ListApplications

查询应用列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    optional    string    query    应用ID（长度32）。
  --domain_id
    optional    string    query    租户ID。
  --enterprise_id
    optional    string    query    配额单元ID（长度32）。
  --incharger
    optional    string    query    负责人（长度0-64）。
  --name
    optional    string    query    应用名称（长度1-64）。
  --pageNo
    optional    string    query    分页查询的起始位置，默认值为1。
  --pageSize
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --project_id
    optional    string    query    资源空间ID（已废弃）。
  --sortKey
    optional    string    query    排序字段：支持名称（name）。
  --sortOrder
    optional    string    query    排序方式：升序（asc）或者降序（desc）。
  --status
    optional    string    query    应用状态：运行中（running），待提交（waiting_commit），待审批（waiting_approval），待删除(waiting_delete)。
  --top_vdc_id
    optional    string    query    上层vdc id（长度32）。
  --type_id
    optional    string    query    应用类型ID（长度32）。
  --vdc_id
    optional    string    query    vdc id（长度32）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_id": "value",
    "domain_id": "value",
    "enterprise_id": "value",
    "incharger": "value",
    "name": "value",
    "pageNo": "value",
    "pageSize": "value",
    "project_id": "value",
    "sortKey": "value",
    "sortOrder": "value",
    "status": "value",
    "top_vdc_id": "value",
    "type_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application": [
    {
      "alarm": {
        "critical": 0,
        "major": 0,
        "minor": 0,
        "warning": 0
      },
      "attachmentId": "attachmentId1",
      "attachmentName": "attachment",
      "attachmentSize": "1024",
      "comment": "approved",
      "create_time": "2019-03-21 12:57:19",
      "creator": "B",
      "descriptions": "9e5466bsdfsdf89sdfsdf3sdfsdf7cea3e637503",
      "id": "123k1j2-b3jkjkj-21n3jl12-3lioixo1-huxouhug32",
      "inCharger": "A",
      "inchargerDescription": "xxx",
      "inchargerEmail": "xxxx@example.com",
      "inchargerPhone": "xxxx",
      "name": "application_1",
      "portal": [
        {
          "description": "管理控制台2",
          "name": "云环境"
        },
        {
          "description": "管理控制台（ABC）1",
          "name": "本地环境"
        }
      ],
      "project": {
        "id": "12sdew334",
        "name": "project_1"
      },
      "status": "online",
      "supporter": "C",
      "supporterDescription": "xxx",
      "supporterEmail": "xxxx@example.com",
      "supporterPhone": "xxxx",
      "type": {
        "id": "su23233239",
        "name": "bigDataApplication"
      },
      "vdc": {
        "id": "123fe34",
        "name": "vdc_1"
      },
      "version": "v3"
    },
    {
      "alarm": {
        "critical": 0,
        "major": 0,
        "minor": 0,
        "warning": 0
      },
      "attachmentId": "attachmentId2",
      "attachmentName": "attachment",
      "attachmentSize": "1024",
      "comment": "approved",
      "create_time": "2019-03-22 15:52:11",
      "creator": "F",
      "descriptions": "9e54sdfsdfdfdsfdsfbsdfsdfcea3e637503",
      "id": "1w12aweaw2-b312312-21ndf12-3eaweawxo1-huxgfr332",
      "inCharger": "D",
      "inCharger_infos": [
        {
          "description": "xxx",
          "email": "xxx@example.com",
          "name": "xxx",
          "phone": "xx-xxxx"
        },
        {
          "description": "xxx",
          "email": "xx@example.com",
          "name": "xxx1",
          "phone": "xx-xxx"
        }
      ],
      "inchargerDescription": "xxx",
      "inchargerEmail": "xxxx@example.com",
      "inchargerPhone": "xxx",
      "name": "application_2",
      "portal": [
        {
          "description": "管理控制台2",
          "name": "云环境"
        },
        {
          "description": "管理控制台（ABC）1",
          "name": "本地环境"
        }
      ],
      "project": {
        "id": "aweaweaw334",
        "name": "project_2"
      },
      "status": "offline",
      "supporter": "G",
      "supporterDescription": "xxx",
      "supporterEmail": "xxxx@example.com",
      "supporterPhone": "xxx",
      "supporter_infos": [
        {
          "description": "xxx",
          "email": "xxx@example.com",
          "name": "xxx",
          "phone": "xx-xxx"
        },
        {
          "description": "xxx",
          "email": "xxxx@example.com",
          "name": "xxxx2",
          "phone": "xxx-xxxx"
        }
      ],
      "type": {
        "id": "su23233239r",
        "name": "bigDataApplication"
      },
      "vdc": {
        "id": "12as33ar34",
        "name": "vdc_2"
      },
      "version": "v3"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
