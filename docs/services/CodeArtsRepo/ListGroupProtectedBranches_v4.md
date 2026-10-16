# ListGroupProtectedBranches

获取代码组下保护分支列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/protected-branches`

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
  --user_actions
    required    boolean    query    **参数解释：**
    是否返回带有user_action结构的数据，user_action结构的数据为最新的结构，推荐传参为true
    **约束限制：**
    true,false
    **取值范围：**
    true,false
    **默认取值：**
    默认不传参
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    检索内容
    **约束限制：**
    保护分支名称
    **取值范围：**
    保护分支名称
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --skeleton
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
    "search": "value",
    "user_actions": true
  }
}
```

```bash
hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
[
  {
    "actions": [
      {
        "action": "push",
        "addition_switchers": [
          {
            "enable": false,
            "name": "allowed_force_push"
          }
        ],
        "enable": true,
        "roles": [],
        "user_teams": [],
        "users": []
      },
      {
        "action": "merge",
        "addition_switchers": null,
        "enable": false,
        "roles": null,
        "user_teams": null,
        "users": null
      }
    ],
    "id": 250,
    "name": 3,
    "namespace_id": 2111955766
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
