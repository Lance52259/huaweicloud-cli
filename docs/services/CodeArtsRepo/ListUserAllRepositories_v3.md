# ListUserAllRepositories

获取用户的所有仓库信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_index
    optional    integer    query    分页索引，从1开始计数
  --page_size
    optional    integer    query    每页条目数
  --search
    optional    string    query    搜索关键字
```

## 请求示例

```bash
hcloud CodeArtsRepo ListUserAllRepositories/v3 --cli-profile=profileName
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
  result.repositories.[N].created_at
    string    创建时间
  result.repositories.[N].creator_name
    string    创建者的用户名，在用户是租户的情况下，用户名和租户名相等
  result.repositories.[N].domain_name
    string    创建者的租户名
  result.repositories.[N].group_name
    string    仓库组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228 )
  result.repositories.[N].https_url
    string    使用 https 克隆仓库时所使用的 url
  result.repositories.[N].iam_user_uuid
    string    用户的 iam user uuid
  result.repositories.[N].is_owner
    integer    当前用户是否是仓库的创建者，1：是，0：不是
  result.repositories.[N].lfs_size
    string    仓库 LFS 容量，单位为M，大于 1024M 则单位为 G
  result.repositories.[N].project_is_deleted
    string    项目是否被删除
  result.repositories.[N].project_uuid
    string    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  result.repositories.[N].repository_id
    integer    仓库主键id
  result.repositories.[N].repository_name
    string    仓库名
  result.repositories.[N].repository_size
    string    仓库总容量 = 仓库 LFS 容量 + git 库容量，单位为M，大于 1024M 则单位为 G
  result.repositories.[N].repository_uuid
    string    仓库uuid(由CreateRepository接口返回)
  result.repositories.[N].ssh_url
    string    使用 ssh 方式克隆仓库时所使用的 url
  result.repositories.[N].star
    boolean    当前用户是否收藏该仓库
  result.repositories.[N].status
    integer    仓库状态， 0：仓库正常创建成功
    1：仓库创建中
    2：创建失败
    3：仓库冻结
    4：仓库已经关闭
  result.repositories.[N].updated_at
    string    更新时间
  result.repositories.[N].userRole
    integer    用户在仓库中的权限:20：只读成员
    30：普通成员
    40：管理员
  result.repositories.[N].visibility_level
    integer    是否可见：0私有仓库，20公有仓库
  result.repositories.[N].web_url
    string    web url 路径，访问它将跳转至仓库详情页
  result.total
    integer    仓库总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "repositories": {
      "created_at": "2019-10-15 11:00:11",
      "creator_name": "repo",
      "domain_name": "repo",
      "group_name": "test_new00001",
      "https_url": "https://repo.alpha.devcloud.inhuawei.com/test_new00001/test.git",
      "iam_user_uuid": "a618e34bd5704be3ae3395dfede06041",
      "is_owner": 1,
      "lfs_size": "0.00M",
      "project_is_deleted": "false",
      "project_uuid": "dc19b3ca6f334ce894a1ec467689797d",
      "repository_id": 468564,
      "repository_name": "test",
      "repository_size": "0.05M",
      "repository_uuid": "0bf1e7ceb5b341318cb72b42901abe54",
      "ssh_url": "git@repo.alpha.devcloud.inhuawei.com:test_new00001/test.git",
      "star": true,
      "status": 0,
      "updated_at": "2019-10-15 11:00:11",
      "userRole": null,
      "visibility_level": 0,
      "web_url": "https://alpha.devcloud.inhuawei.com/repo/468564/home"
    },
    "total": 29
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
