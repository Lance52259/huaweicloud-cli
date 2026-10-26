# ListPersonalRepositoryImportRecords

查看当前用户仓库导入任务列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/repository-import-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --created_after
    optional    string    query    **参数解释：**
    筛选在该时间之后导入的
  --created_before
    optional    string    query    **参数解释：**
    筛选在该时间之前导入的
  --finished_after
    optional    string    query    **参数解释：**
    筛选在该时间之后导入完成的
  --finished_before
    optional    string    query    **参数解释：**
    筛选在该时间之前导入完成的
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序方式。
    **取值范围：**
    - created_at, 导入时间
    - source_repo_name, 源仓库路径
    - size, 源仓库容量
  --search
    optional    string    query    **参数解释：**
    搜索仓库
  --sort
    optional    string    query    **参数解释：**
    返回排序
    - asc 正序返回
    - desc 倒序返回
  --source_type
    optional    string    query    **参数解释：**
    导入来源
    **取值范围：**
    - gitee
    - self_managed_gitlab
    - gitlab
    - github
    - git
    - svn
    - coding
    - bitbucket
    - gerrit
    - codeup
  --state
    optional    string    query    **参数解释：**
    状态
    **取值范围：**
    - finished, 导入成功
    - fail, 导入失败
    - importing, 导入中
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "created_after": "value",
    "created_before": "value",
    "finished_after": "value",
    "finished_before": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "source_type": "value",
    "state": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2025-05-26T10:54:37+08:00",
    "finished_at": "2025-05-26T10:54:39+08:00",
    "id": 2623,
    "origin_full_name": "3fba70fab5864b40bb759b5466f34e87/007",
    "repository": {
      "archived": false,
      "created_at": "2025-05-26T10:54:37+08:00",
      "description": "描述",
      "develop_mode": "normal",
      "http_url_to_repo": "https://example.com/3fba70fab5864b40bb759b5466f34e87/007test.git",
      "id": 2112032644,
      "moderation_result": true,
      "name": "007test",
      "name_with_namespace": "3fba70fab5864b40bb759b5466f34e87 / 007test",
      "path": "007test",
      "path_with_namespace": "3fba70fab5864b40bb759b5466f34e87/007test",
      "project_id": "3fba70fab5864b40bb759b5466f34e87",
      "project_name": "Scrum0520north7",
      "ssh_url_to_repo": "git@example.com:3fba70fab5864b40bb759b5466f34e87/007test.git",
      "updated_at": "2025-05-26T10:54:37+08:00"
    },
    "repository_size": 0,
    "source_type": "git",
    "source_url": "https://example.com/3fba70fab5864b40bb759b5466f34e87/007.git",
    "state": "finished",
    "target_full_name": "Scrum0520north7/007test",
    "target_project_id": "3fba70fab5864b40bb759b5466f34e87"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
