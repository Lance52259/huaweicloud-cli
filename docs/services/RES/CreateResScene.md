# CreateResScene

在指定工作空间下面创建自定义场景。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/scenes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id。
  --category
    required    string    body    场景类型：
    - customize，自定义推荐
  --datasource_id
    required    string    body    数据源id。
  --scene_name
    required    string    body    场景名称，1-64位的字母、数字、下划线、中划线组合。
  --service_type
    required    string    body    服务类型：
    - rank，排序服务
    - rec，推荐服务
  --specs_config.offline
    required    string    body    离线计算规格。
  --type
    required    string    body    场景类型：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
  --ds_config.category_type
    optional    string    body    物品类别。
  --ds_config.time_interval
    optional    integer    body    数据选择(天)。
  --specs_config.nearline
    optional    string    body    实时计算规格。
  --specs_config.online_tps
    optional    integer    body    在线服务最大并发数。
  --specs_config.rank
    optional    string    body    深度学习计算规格。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RES CreateResScene --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES CreateResScene --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "string",
    "datasource_id": "string",
    "ds_config": {
      "category_type": "string",
      "time_interval": 0
    },
    "scene_name": "string",
    "service_type": "string",
    "specs_config": {
      "nearline": "string",
      "offline": "string",
      "online_tps": 0,
      "rank": "string"
    },
    "type": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "X-Auth-Token": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RES CreateResScene --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  message
    string    返回消息（请求成功时，不返回此字段）。
  scene.category
    string    类型。
  scene.type
    string    场景类型。
  scene.scene_name
    string    场景名称。
  scene.scene_id
    string    场景id。
  scene.datasource_id
    string    数据源id。
  scene.status
    string    状态。
  scene.created_at
    integer    创建时间。
  scene.update_at
    integer    更新时间。
  scene.workspace_id
    string    工作空间id。
  scene.service_type
    string    服务类型。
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
    "scene_id": "f715e1c61f1f40489b2e4594650fffd8",
    "scene_name": "jby-test-0227-4",
    "service_type": "rank",
    "status": "INITIALIZED",
    "type": "UI",
    "update_at": 0,
    "workspace_id": "68887f2a855f45e7ab4850ecc7ca28c2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
