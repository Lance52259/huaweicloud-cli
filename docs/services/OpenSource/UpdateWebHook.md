# UpdateWebHook

修改项目的webhook

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`PUT /v1/projects/{{namespace}}/{{project}}/hooks/{{hook_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OpenSource UpdateWebHook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OpenSource UpdateWebHook --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "issues_events": true,
    "merge_requests_events": true,
    "name": "string",
    "note_events": true,
    "push_events": true,
    "push_events_branch_filter": "string",
    "tag_push_events": true,
    "token": "string",
    "token_type": "string",
    "url": "string"
  },
  "path": {
    "hook_id": 1,
    "namespace": "value",
    "project": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OpenSource UpdateWebHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
