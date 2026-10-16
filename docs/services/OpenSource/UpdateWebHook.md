# UpdateWebHook

修改项目的webhook

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`PUT /v1/projects/{{namespace}}/{{project}}/hooks/{{hook_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --hook_id
    required    integer    path    Hook ID
  --namespace
    required    string    path    仓库所属空间
  --project
    required    string    path    仓库名
  --url
    required    string    body    wenhook url
  --issues_events
    optional    boolean    body    创建issue事件
  --merge_requests_events
    optional    boolean    body    合并请求事件
  --name
    optional    string    body    webhook名字
  --note_events
    optional    boolean    body    评论事件
  --push_events
    optional    boolean    body    提交代码事件
  --push_events_branch_filter
    optional    string    body    触发hook的分支，在该分支上提交代码才会触发hook，仅限push_events
  --tag_push_events
    optional    boolean    body    创建tag事件
  --token
    optional    string    body    hook token
  --token_type
    optional    string    body    token类型，目前支持'X-Auth-Token'和'X-CodeHub-Token'
```

## 请求示例

1. 执行 `hcloud OpenSource UpdateWebHook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OpenSource UpdateWebHook --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "issues_events": true,
    "merge_requests_events": true,
    "name": "value",
    "note_events": true,
    "push_events": true,
    "push_events_branch_filter": "value",
    "tag_push_events": true,
    "token": "value",
    "token_type": "value",
    "url": "value"
  },
  "path": {
    "hook_id": 1,
    "namespace": "value",
    "project": "value"
  }
}
```

```bash
hcloud OpenSource UpdateWebHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    hook id
  issues_events
    boolean    是否是issue事件
  merge_requests_events
    boolean    是否是合并请求事件
  note_events
    boolean    是否是评论事件
  push_events
    boolean    是否是提交代码事件
  push_events_branch_filter
    string    触发hook的分支，在该分支上提交代码才会触发hook，仅限push_events
  tag_push_events
    boolean    是否是创建标签事件
  token
    string    token
  token_type
    string    token类型
  url
    string    hook url，即钩子回调的地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 10,
  "issues_events": false,
  "merge_requests_events": false,
  "note_events": false,
  "push_events": true,
  "push_events_branch_filter": "master",
  "tag_push_events": false,
  "token": "MIIThwYJKoZIhvcNAQcCoIITeDCCE......",
  "token_type": "X-Auth-Token",
  "url": "http://example.huawei.com/api/v1/webhook"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
