# ShowResourcePermissions

获取代码组中指定权限资源下的权限矩阵。
说明：
(a) 权限资源：CodeArtsRepo中需要鉴权的对象。代码组层级的权限资源有：代码组、仓库、代码、成员、Tag、合并请求&变更请求、标签。<动作 + 权限资源> 就构成权限点，如：新建仓库、下载代码、添加成员等。权限点是CodeArtsRepo鉴权的基本单位。
(b) 权限矩阵：记录了角色和权限点之间的关联关系，即记录了角色有哪些权限，没有哪些权限。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/permissions-resources/{{resource_id}}`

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
  --resource_id
    required    integer    path    **参数解释：**
    资源Id，通过获取代码组权限资源点列表获取的数据中的Id
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": 1,
    "resource_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "order": 1,
    "resource_permissions": {
      "create": {
        "action": "create",
        "display_name": "create",
        "display_name_cn": "新建",
        "editable": true,
        "enabled": true,
        "permission_id": 1
      },
      "delete": {
        "action": "delete",
        "display_name": "delete",
        "display_name_cn": "删除",
        "editable": true,
        "enabled": true,
        "permission_id": 3
      },
      "fork": {
        "action": "fork",
        "display_name": "fork",
        "display_name_cn": "fork",
        "editable": true,
        "enabled": true,
        "permission_id": 2
      },
      "setting": {
        "action": "setting",
        "display_name": "setting",
        "display_name_cn": "设置",
        "editable": true,
        "enabled": true,
        "permission_id": 30
      }
    },
    "role_id": "d4b6fd9af7e34b168de2fef683058f13",
    "role_name": "Project manager",
    "role_name_cn": "项目经理"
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
