# ListResScenes

查询当前工作空间下的场景列表。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/scenes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id。
  --category
    required    string    query    场景类型：
    - customize，自定义推荐
    - intelligent，智能场景
```

## 请求示例

```bash
hcloud RES ListResScenes --cli-profile=profileName --project_id=value --workspace_id=value --category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  res_scenes.[N].category
    string    类型。
  res_scenes.[N].datasource_id
    string    数据源id。
  res_scenes.[N].ds_config.offline.user_url
    string    用户数据url。
  res_scenes.[N].ds_config.offline.item_url
    string    物品数据url。
  res_scenes.[N].ds_config.offline.behavior_url
    string    行为数据url。
  res_scenes.[N].ds_config.nearline.item_topic.name
    string    名称。
  res_scenes.[N].ds_config.nearline.item_topic.id
    string    id。
  res_scenes.[N].ds_config.nearline.user_topic.name
    string    名称。
  res_scenes.[N].ds_config.nearline.user_topic.id
    string    id。
  res_scenes.[N].ds_config.nearline.behavior_topic.name
    string    名称。
  res_scenes.[N].ds_config.nearline.behavior_topic.id
    string    id。
  res_scenes.[N].scene_id
    string    场景id。
  res_scenes.[N].scene_name
    string    场景名称。
  res_scenes.[N].type
    string    场景类型。
  res_scenes.[N].service_type
    string    服务类型。
  res_scenes.[N].status
    string    状态。
  res_scenes.[N].workspace_id
    string    工作空间id。
  res_scenes.[N].created_at
    integer    创建时间。
  res_scenes.[N].update_at
    integer    更新时间。
  res_scenes.[N].specs_config.offline
    string    离线计算规格。
  res_scenes.[N].specs_config.nearline
    string    实时计算规格。
  res_scenes.[N].specs_config.rank
    string    深度学习计算规格。
  res_scenes.[N].specs_config.online_tps
    integer    在线服务最大并发数。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "res_scenes": [
    {
      "category": "customize",
      "created_at": 0,
      "datasource_id": "1f0affe98a7844ca920f47a2b7e7abae",
      "ds_config": {
        "time_interval": 300
      },
      "scene_id": "01040139fde2434eb7f0dfab597a3614",
      "scene_name": "cyd-scene",
      "service_type": "rec",
      "specs_config": {
        "nearline": "2CU",
        "offline": "4CU",
        "online_tps": 10,
        "rank": "16CU"
      },
      "status": "PRE_START",
      "type": "UI",
      "update_at": 0,
      "workspace_id": "68887f2a855f45e7ab4850ecc7ca28c2"
    },
    {
      "category": "customize",
      "created_at": 0,
      "datasource_id": "6a3475a7dd11492e8d14f73a3719333b",
      "ds_config": {
        "time_interval": 30
      },
      "scene_id": "159a4b7ea15a43abb469ef2a7739bae4",
      "scene_name": "jby-test-0102",
      "service_type": "rank",
      "specs_config": {
        "nearline": "2CU",
        "offline": "4CU",
        "online_tps": 10,
        "rank": "16CU"
      },
      "status": "INITIALIZED",
      "type": "UI",
      "update_at": 0,
      "workspace_id": "68887f2a855f45e7ab4850ecc7ca28c2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
