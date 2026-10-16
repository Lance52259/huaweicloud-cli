# ShowResScene

查询指定场景的详情。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/scenes/{{scene_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scene_id
    required    string    path    场景id。
  --workspace_id
    required    string    path    工作空间id。
```

## 请求示例

```bash
hcloud RES ShowResScene --cli-profile=profileName --project_id=value --scene_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  scene.category
    string    类型。
  scene.datasource_id
    string    数据源id。
  scene.ds_config.offline.user_url
    string    用户数据url。
  scene.ds_config.offline.item_url
    string    物品数据url。
  scene.ds_config.offline.behavior_url
    string    行为数据url。
  scene.ds_config.nearline.item_topic.name
    string    名称。
  scene.ds_config.nearline.item_topic.id
    string    id。
  scene.ds_config.nearline.user_topic.name
    string    名称。
  scene.ds_config.nearline.user_topic.id
    string    id。
  scene.ds_config.nearline.behavior_topic.name
    string    名称。
  scene.ds_config.nearline.behavior_topic.id
    string    id。
  scene.scene_id
    string    场景id。
  scene.scene_name
    string    场景名称。
  scene.type
    string    场景类型。
  scene.service_type
    string    服务类型。
  scene.status
    string    状态。
  scene.workspace_id
    string    工作空间id。
  scene.created_at
    integer    创建时间。
  scene.update_at
    integer    更新时间。
  scene.specs_config.offline
    string    离线计算规格。
  scene.specs_config.nearline
    string    实时计算规格。
  scene.specs_config.rank
    string    深度学习计算规格。
  scene.specs_config.online_tps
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
  "scene": {
    "category": "customize",
    "created_at": 1584628346333,
    "datasource_id": "6a3475a7dd11492e8d14f73a3719333b",
    "ds_config": {
      "time_interval": 30
    },
    "scene_id": "f715e1c61f1f40489b2e4594650fffd8",
    "scene_name": "jby-test-0227-4",
    "service_type": "rank",
    "specs_config": {
      "nearline": "2CU",
      "offline": "4CU",
      "online_tps": 10,
      "rank": "8CU"
    },
    "status": "INITIALIZED",
    "type": "UI",
    "update_at": 1584628346333,
    "workspace_id": "68887f2a855f45e7ab4850ecc7ca28c2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
