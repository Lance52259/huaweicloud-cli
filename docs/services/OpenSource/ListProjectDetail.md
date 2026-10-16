# ListProjectDetail

获取指定的项目详情。

如果项目是公开的，接口可无认证调用。

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{namespace}}/{{project}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    仓库所属空间
  --project
    required    string    path    仓库名
```

## 请求示例

```bash
hcloud OpenSource ListProjectDetail --cli-profile=profileName --namespace=value --project=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  branch_count
    integer    分支数
  default_branch
    string    默认分支
  description
    string    项目描述
  empty_repo
    boolean    是否是空仓
  forks_count
    integer    项目fork数
  http_url_to_repo
    string    https方式克隆地址
  id
    integer    项目id
  last_activity_at
    string    最近活跃时间
  name
    string    项目名
  name_with_namespace
    string    项目全名
  open_issues_count
    integer    打开issue的数量
  open_merge_requests_count
    integer    打开合并请求数
  path
    string    项目路径
  path_with_namespace
    string    项目全路径
  ssh_url_to_repo
    string    ssh方式克隆地址
  star_count
    integer    项目关注数
  starred
    boolean    项目是否被当前用户关注
  tag_count
    integer    标签数
  visibility
    string    项目可见性
  web_url
    string    仓库web地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_count": 1,
  "default_branch": "master",
  "description": "Demo项目",
  "empty_repo": false,
  "http_url_to_repo": "https://code.opensource.cn-north-7.ulanqab.huawei.com/DevCloud/DevToCloud.git",
  "id": 12,
  "last_activity_at": "2020-09-22T11:06:41.098Z",
  "name": "DevToCloud",
  "name_with_namespace": "DevCloud / DevToCloud",
  "namespace": {
    "full_path": "DevCloud",
    "name": "DevCloud",
    "path": "DevCloud"
  },
  "open_issues_count": 0,
  "path": "DevToCloud",
  "path_with_namespace": "DevCloud/DevToCloud",
  "ssh_url_to_repo": "git@code.opensource.cn-north-7.ulanqab.huawei.com:DevCloud/DevToCloud.git",
  "star_count": 0,
  "starred": false,
  "tag_count": 0,
  "visibility": "public",
  "web_url": "https://opensource.cn-north-7.ulanqab.huawei.com/DevCloud/DevToCloud"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
