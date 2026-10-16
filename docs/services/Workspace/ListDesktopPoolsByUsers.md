# ListDesktopPoolsByUsers

该接口用于查询用户所关联的桌面池列表

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/statistics/by-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-10，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --user_ids
    optional    array<string>    query    待查询的用户id列表
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopPoolsByUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopPoolsByUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopPoolsByUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].user_id
    string    用户id
  users.[N].desktop_pool_count
    integer    桌面池数
  users.[N].desktop_pools.[N].desktop_pool_id
    string    桌面池id
  users.[N].desktop_pools.[N].desktop_pool_name
    string    桌面池名称
  users.[N].desktop_pools.[N].is_attached
    boolean    是否分配了桌面
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "desktop_pools": [
        {
          "desktop_pool_id": "1ad74b36-0de7-45fe-aed3-6cb047d69e99",
          "desktop_pool_name": "yay-test",
          "is_attached": false
        }
      ],
      "user_id": "user_id"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
