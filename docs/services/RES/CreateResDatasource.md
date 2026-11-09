# CreateResDatasource

在指定的工作空间下面创建一个新的数据源。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RES CreateResDatasource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES CreateResDatasource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_config": {
      "nearline": {
        "behavior_topic": {
          "id": "string",
          "name": "string"
        },
        "item_topic": {
          "id": "string",
          "name": "string"
        },
        "user_topic": {
          "id": "string",
          "name": "string"
        }
      },
      "offline": {
        "behavior_url": "string",
        "item_url": "string",
        "user_url": "string"
      }
    },
    "datasource_name": "string",
    "specs_config": {
      "nearline": "string",
      "offline": "string",
      "online_tps": 0,
      "rank": "string"
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RES CreateResDatasource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
