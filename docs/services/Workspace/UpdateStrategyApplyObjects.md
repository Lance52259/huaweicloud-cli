# UpdateStrategyApplyObjects

批量操作指定策略关联的应用对象。
- 支持批量删除和批量新增两种操作类型
- operate_type为1时执行批量删除，operate_type为2时执行批量新增

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}/apply-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    策略ID
  --operate_type
    required    integer    body    操作类型：1-批量删除 2-批量新增
  --add_objects.[N].object_id
    optional    string    body    对象ID（object_type为ALL_DESKTOPS或ALL_USERS时可为null）
  --add_objects.[N].object_type
    optional    string    body    应用对象类型，包括DESKTOP（单桌面）、ALL_DESKTOPS（全部桌面）、DESKTOP_POOL（桌面池）、DESKTOP_TAG（桌面标签）、ALL_USERS（全部用户）、USER（单个用户）、USER_GROUP（用户组）
  --delete_ids.[N]
    optional    array<string>    body    批量删除的应用对象ID列表（operate_type为1时必填）
```

## 请求示例

1. 执行 `hcloud Workspace UpdateStrategyApplyObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateStrategyApplyObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_objects": [
      {
        "object_id": "value",
        "object_type": "value"
      }
    ],
    "delete_ids": [
      {}
    ],
    "operate_type": 1
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateStrategyApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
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
{
  "strategy_ids": [
    "strategy-001"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
