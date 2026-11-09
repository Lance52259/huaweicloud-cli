# CreateTenantUpgradeStrategy

创建升级策略，同时支持关联应用对象。
- 策略名称在当前项目下唯一
- 创建后默认按优先级参与升级匹配

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/upgrade-strategy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_force_upgrade
    required    integer    body    是否强制升级：0-否 1-是
  --min_version
    required    string    body    低于此版本升级
  --strategy_name
    required    string    body    策略名称
  --strategy_type
    required    integer    body    策略类型：0-服务端 1-客户端
  --target_version
    required    string    body    升级目标版本
  --apply_objects.[N].object_id
    optional    string    body    对象ID（object_type为ALL_DESKTOPS或ALL_USERS时可为null）
  --apply_objects.[N].object_type
    optional    string    body    应用对象类型，包括DESKTOP（单桌面）、ALL_DESKTOPS（全部桌面）、DESKTOP_POOL（桌面池）、DESKTOP_TAG（桌面标签）、ALL_USERS（全部用户）、USER（单个用户）、USER_GROUP（用户组）
  --status
    optional    integer    body    状态：0-禁用 1-启用
  --strategy_desc
    optional    string    body    策略描述
  --strategy_priority
    optional    integer    body    优先级（数值越小优先级越高）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateTenantUpgradeStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateTenantUpgradeStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "string",
        "object_type": "DESKTOP"
      }
    ],
    "is_force_upgrade": 0,
    "min_version": "string",
    "status": 0,
    "strategy_desc": "string",
    "strategy_name": "string",
    "strategy_priority": 0,
    "strategy_type": 0,
    "target_version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateTenantUpgradeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
