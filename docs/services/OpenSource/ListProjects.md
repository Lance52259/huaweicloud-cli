# ListProjects

获取当前用户可见的项目列表。

当无认证调用时，仅返回公开的项目列表。

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`GET /v1/projects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --forked
    optional    boolean    query    当前用户fork的项目
  --limit
    optional    integer    query    每页显示的条目数量
  --membership
    optional    boolean    query    当前用户所在的项目
  --offset
    optional    integer    query    页码，默认为1。
    
    取值大于等于1。
  --owned
    optional    boolean    query    当前用户管理的项目
  --search
    optional    string    query    搜索关键字，根据项目名、项目路径搜索
  --starred
    optional    boolean    query    当前用户关注的项目
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OpenSource ListProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OpenSource ListProjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "forked": true,
    "limit": 1,
    "membership": true,
    "offset": 1,
    "owned": true,
    "search": "value",
    "starred": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OpenSource ListProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_list.[N].branch_count
    integer    分支数
  project_list.[N].default_branch
    string    默认分支
  project_list.[N].description
    string    项目描述
  project_list.[N].empty_repo
    boolean    是否是空仓
  project_list.[N].forks_count
    integer    项目fork数
  project_list.[N].http_url_to_repo
    string    https方式克隆地址
  project_list.[N].id
    integer    项目id
  project_list.[N].last_activity_at
    string    最近活跃时间
  project_list.[N].name
    string    项目名
  project_list.[N].name_with_namespace
    string    项目全名
  project_list.[N].open_issues_count
    integer    打开issue的数量
  project_list.[N].open_merge_requests_count
    integer    打开合并请求数
  project_list.[N].path
    string    项目路径
  project_list.[N].path_with_namespace
    string    项目全路径
  project_list.[N].ssh_url_to_repo
    string    ssh方式克隆地址
  project_list.[N].star_count
    integer    项目关注数
  project_list.[N].starred
    boolean    项目是否被当前用户关注
  project_list.[N].tag_count
    integer    标签数
  project_list.[N].visibility
    string    项目可见性
  project_list.[N].web_url
    string    仓库web地址
  total_count
    integer    项目总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_list": [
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
  ],
  "total_count": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
