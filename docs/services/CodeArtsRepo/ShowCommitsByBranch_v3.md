# ShowCommitsByBranch

根据仓库组名、仓库名和分支获取提交列表。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{group_name}}/{{repository_name}}/commits`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_name
    required    string    path    仓库组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228 )
  --repository_name
    required    string    path    仓库名
  --ref_name
    required    string    query    分支或标签名，支持SHA格式
  --page_index
    optional    integer    query    分页索引
  --page_size
    optional    integer    query    分页索引
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowCommitsByBranch/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowCommitsByBranch/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_name": "value",
    "repository_name": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "ref_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowCommitsByBranch/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.commits.[N].author_email
    string    作者邮箱
  result.commits.[N].author_name
    string    作者
  result.commits.[N].authored_date
    string    作者提交时间
  result.commits.[N].committed_date
    string    提交时间
  result.commits.[N].committer_email
    string    提交作者邮箱
  result.commits.[N].committer_name
    string    提交作者
  result.commits.[N].format
    object    文件变更的详情信息，其格式由请求查询参数 stat_format 决定
  result.commits.[N].id
    string    提交对应的SHA id
  result.commits.[N].message
    string    提交的信息
  result.commits.[N].parent_ids.[N]
    array<string>    父提交id
  result.total
    integer    提交总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "commits": [
      {
        "author_email": "repo@huawei.com",
        "author_name": "repo",
        "authored_date": null,
        "committed_date": "2019-10-15 09:40:29",
        "committer_email": "repo@huawei.com",
        "committer_name": "repo",
        "id": "a27fafa7d8da2dd55f691bef989226d22f50d8ce",
        "message": "Initial commit",
        "parent_ids": []
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
