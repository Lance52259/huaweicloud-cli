# AddHooks

提交代码自动触发编译构建，添加仓库钩子

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v1/repositories/{{group_name}}/{{repository_name}}/hooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_name
    required    string    path    组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228 )
  --repository_name
    required    string    path    仓库名
  --hook_events.[N]
    required    array<string>    body    触发事件
  --hook_url
    required    string    body    触发url
  --service
    required    string    body    事件来源
  --token
    optional    string    body    安全令牌
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo AddHooks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddHooks/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hook_events": [
      {}
    ],
    "hook_url": "value",
    "service": "value",
    "token": "value"
  },
  "path": {
    "group_name": "value",
    "repository_name": "value"
  }
}
```

```bash
hcloud CodeArtsRepo AddHooks/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.build_events
    boolean    是否触发build_events事件
  result.created_at
    string    仓库统计创建的时间
  result.enable_ssl_verification
    boolean    是否使用ssl验证
  result.id
    integer    hook id
  result.issues_events
    boolean    是否触发issues_events事件
  result.merge_requests_events
    boolean    是否触发merge_requests_events事件
  result.note_events
    boolean    是否触发note_events事件
  result.pipeline_events
    boolean    是否触发pipeline_events事件
  result.project_id
    integer    仓库id
  result.push_events
    boolean    是否触发push_events事件
  result.repository_update_events
    boolean    是否触发repository_update_events事件
  result.tag_push_events
    boolean    是否触发tag_push_events事件
  result.wiki_page_events
    boolean    是否触发wiki_page_events事件
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "build_events": null,
    "created_at": "2019-10-23 17:29:56",
    "enable_ssl_verification": false,
    "id": 5609,
    "issues_events": false,
    "merge_requests_events": false,
    "note_events": false,
    "pipeline_events": false,
    "project_id": 453489,
    "push_events": true,
    "repository_update_events": false,
    "tag_push_events": false,
    "wiki_page_events": false
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
