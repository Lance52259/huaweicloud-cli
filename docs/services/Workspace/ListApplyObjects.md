# ListApplyObjects

分页查询指定策略下的应用对象列表。
- 支持按应用对象名称模糊匹配
- 按策略ID精确匹配

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}/apply-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    策略ID（精确查询）
  --limit
    optional    integer    query    每页数量，默认10，最大100
  --object_name
    optional    string    query    应用对象名称（支持模糊查询）
  --object_type
    optional    string    query    应用对象类型，包括DESKTOP、ALL_DESKTOPS、DESKTOP_POOL、DESKTOP_TAG、ALL_USERS、USER、USER_GROUP
  --offset
    optional    integer    query    偏移量，默认0
```

## 请求示例

1. 执行 `hcloud Workspace ListApplyObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListApplyObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  },
  "query": {
    "limit": 1,
    "object_name": "value",
    "object_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数量
  apply_objects.[N].id
    string    id
  apply_objects.[N].object_id
    string    对象id
  apply_objects.[N].object_type
    string    对象类型
  apply_objects.[N].object_name
    string    对象名称
  apply_objects.[N].object_domain
    string    域名称（用户）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_objects": [
    {
      "id": "id-001",
      "object_domain": "wks.com",
      "object_id": "desktop-001",
      "object_name": "测试桌面1",
      "object_type": "DESKTOP"
    }
  ],
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
