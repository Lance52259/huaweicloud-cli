# ListGroupUserGroups

组织下查询成员组列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/user-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    组织下用户组id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 345,
    "member_count": 1,
    "name": "team1",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
  },
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 346,
    "member_count": 1,
    "name": "team2",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Project Not Found。Project Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
