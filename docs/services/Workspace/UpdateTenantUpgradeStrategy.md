# UpdateTenantUpgradeStrategy

修改升级策略，同时支持更新关联的应用对象信息。
- 仅传入的字段会被更新，未传入的字段保持不变

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    策略ID
  --apply_objects.[N].object_id
    optional    string    body    对象ID（object_type为ALL_DESKTOPS或ALL_USERS时可为null）
  --apply_objects.[N].object_type
    optional    string    body    应用对象类型，包括DESKTOP（单桌面）、ALL_DESKTOPS（全部桌面）、DESKTOP_POOL（桌面池）、DESKTOP_TAG（桌面标签）、ALL_USERS（全部用户）、USER（单个用户）、USER_GROUP（用户组）
  --is_force_upgrade
    optional    integer    body    是否强制升级：0-否 1-是
  --min_version
    optional    string    body    低于此版本升级
  --status
    optional    integer    body    状态：0-禁用 1-启用
  --strategy_desc
    optional    string    body    策略描述
  --strategy_name
    optional    string    body    策略名称
  --strategy_priority
    optional    integer    body    优先级（数值越小优先级越高）
  --target_version
    optional    string    body    升级目标版本
```

## 请求示例

1. 执行 `hcloud Workspace UpdateTenantUpgradeStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateTenantUpgradeStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "value",
        "object_type": "value"
      }
    ],
    "is_force_upgrade": 1,
    "min_version": "value",
    "status": 1,
    "strategy_desc": "value",
    "strategy_name": "value",
    "strategy_priority": 1,
    "target_version": "value"
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateTenantUpgradeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
