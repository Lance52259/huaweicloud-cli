# ShowAssistAuthConfigApplyObjects

查询辅助认证应用对象列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/assist-auth-config/apply-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于分页查询，返回查询应用对象限制。取值范围1-1000，默认值是100。
  --object_name
    optional    string    query    对象名称。
  --object_type
    optional    string    query    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

1. 执行 `hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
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
hcloud Workspace ShowAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  objects.[N].object_type
    string    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
  objects.[N].object_id
    string    用户/用户组id。
  objects.[N].object_name
    string    用户/用户组名称。
  total_count
    integer    满足条件的用户、用户组总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objects": [
    {
      "object_id": "object_id",
      "object_name": "xxxxxx",
      "object_type": "USER"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
