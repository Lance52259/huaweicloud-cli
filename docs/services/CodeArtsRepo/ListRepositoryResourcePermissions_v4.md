# ListRepositoryResourcePermissions

查询仓库权限矩阵配置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repository/{{repository_id}}/permissions/{{resource_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --resource_name
    required    string    path    **参数解释：**
    权限资源名称
    **约束限制：**
    不涉及。
    **取值范围：**
    - repository， 仓库
    - code，代码
    - member，成员
    - branch，分支
    - tag，Tag
    - mr，MR
    - label, 合并请求标签
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1,
    "resource_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "resource_permissions": {
      "delete": {
        "action": "delete",
        "display_name": "delete",
        "display_name_cn": "删除",
        "editable": "true",
        "enabled": "true",
        "permission_id": "3"
      },
      "fork": {
        "action": "fork",
        "display_name": "fork",
        "display_name_cn": "fork",
        "editable": "true",
        "enabled": "true",
        "permission_id": "2"
      }
    },
    "role_id": "d0457f74cc5b43d989ded7248f71b4e5",
    "role_name": "Developer",
    "role_name_cn": "开发人员"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
