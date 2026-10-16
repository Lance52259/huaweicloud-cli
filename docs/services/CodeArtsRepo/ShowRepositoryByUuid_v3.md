# ShowRepositoryByUuid

根据仓库UUID(由CreateRepository接口返回)获取仓库信息仓库信息。返回 包含id，name，组名，仓库访问URL。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_uuid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库的uuid
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryByUuid/v3 --cli-profile=profileName --repository_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.created_at
    string    创建时间
  result.creator_name
    string    创建者的用户名，在用户是租户的情况下，用户名和租户名相等
  result.domain_name
    string    创建者的租户名
  result.group_name
    string    仓库组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228 )
  result.https_url
    string    使用 https 克隆仓库时所使用的 url
  result.iam_user_uuid
    string    用户的 iam user uuid
  result.is_owner
    integer    当前用户是否是仓库的创建者，1：是，0：不是
  result.lfs_size
    string    仓库 LFS 容量，单位为M，大于 1024M 则单位为 G
  result.project_is_deleted
    string    项目是否被删除
  result.project_uuid
    string    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  result.repository_id
    integer    仓库主键id
  result.repository_name
    string    仓库名
  result.repository_size
    string    仓库总容量 = 仓库 LFS 容量 + git 库容量，单位为M，大于 1024M 则单位为 G
  result.repository_uuid
    string    仓库uuid(由CreateRepository接口返回)
  result.ssh_url
    string    使用 ssh 方式克隆仓库时所使用的 url
  result.star
    boolean    当前用户是否收藏该仓库
  result.status
    integer    仓库状态， 0：仓库正常创建成功
    1：仓库创建中
    2：创建失败
    3：仓库冻结
    4：仓库已经关闭
  result.updated_at
    string    更新时间
  result.userRole
    integer    用户在仓库中的权限:20：只读成员
    30：普通成员
    40：管理员
  result.visibility_level
    integer    是否可见：0私有仓库，20公有仓库
  result.web_url
    string    web url 路径，访问它将跳转至仓库详情页
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "created_at": "2019-10-15 09:40:27",
    "creator_name": null,
    "domain_name": null,
    "group_name": "Demo00228",
    "https_url": "https://repo.alpha.devcloud.inhuawei.com/Demo00228/CreatRepository_MI9Af.git",
    "iam_user_uuid": null,
    "is_owner": null,
    "lfs_size": null,
    "project_is_deleted": "false",
    "project_uuid": "4838955a48e2492bbe44b31bc4c272f6",
    "repository_id": 468485,
    "repository_name": "CreatRepository_MI9Af",
    "repository_size": null,
    "repository_uuid": "045ceabb9aea40579d5a759e84fa7f0a",
    "ssh_url": "git@repo.alpha.devcloud.inhuawei.com:Demo00228/CreatRepository_MI9Af.git",
    "star": null,
    "status": null,
    "updated_at": null,
    "userRole": null,
    "visibility_level": 0,
    "web_url": "https://alpha.devcloud.inhuawei.com/repo/468485/home"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
