# CreateResDatasource

在指定的工作空间下面创建一个新的数据源。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id。
  --data_config.offline.behavior_url
    required    string    body    行为数据url。
  --data_config.offline.item_url
    required    string    body    物品数据url。
  --data_config.offline.user_url
    required    string    body    用户数据url。
  --datasource_name
    required    string    body    数据源名称，1-64位字母、数字、下划线、中划线组合。
  --specs_config.offline
    required    string    body    离线计算规格。
  --data_config.nearline.behavior_topic.id
    optional    string    body    id。
  --data_config.nearline.behavior_topic.name
    optional    string    body    名称。
  --data_config.nearline.item_topic.id
    optional    string    body    id。
  --data_config.nearline.item_topic.name
    optional    string    body    名称。
  --data_config.nearline.user_topic.id
    optional    string    body    id。
  --data_config.nearline.user_topic.name
    optional    string    body    名称。
  --specs_config.nearline
    optional    string    body    实时计算规格。
  --specs_config.online_tps
    optional    integer    body    在线服务最大并发数。
  --specs_config.rank
    optional    string    body    深度学习计算规格。
```

## 请求示例

1. 执行 `hcloud RES CreateResDatasource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES CreateResDatasource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_config": {
      "nearline": {
        "behavior_topic": {
          "id": "value",
          "name": "value"
        },
        "item_topic": {
          "id": "value",
          "name": "value"
        },
        "user_topic": {
          "id": "value",
          "name": "value"
        }
      },
      "offline": {
        "behavior_url": "value",
        "item_url": "value",
        "user_url": "value"
      }
    },
    "datasource_name": "value",
    "specs_config": {
      "nearline": "value",
      "offline": "value",
      "online_tps": 1,
      "rank": "value"
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud RES CreateResDatasource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  datasource.datasource_name
    string    数据源名称。
  datasource.workspace_id
    string    工作空间id。
  datasource.datasource_id
    string    数据源id。
  datasource.status
    string    状态。
  datasource.created_at
    integer    创建时间。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasource": {
    "created_at": 1588850804912,
    "datasource_id": "51d48ed2da324cefa1c8336136b36557",
    "datasource_name": "test",
    "status": "Draft",
    "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
  },
  "is_success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
