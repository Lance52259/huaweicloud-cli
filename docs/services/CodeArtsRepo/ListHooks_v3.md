# ListHooks

获取仓库webhook

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{group_name}}/{{repository_name}}/hooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_name
    required    string    path    组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228 )
  --repository_name
    required    string    path    仓库名
  --hook_id
    optional    string    query    hook id
```

## 请求示例

```bash
hcloud CodeArtsRepo ListHooks/v3 --cli-profile=profileName --group_name=value --repository_name=value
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
  result.hooks.[N].build_events
    boolean    是否触发build_events事件
  result.hooks.[N].created_at
    string    仓库统计创建的时间
  result.hooks.[N].enable_ssl_verification
    boolean    是否使用ssl验证
  result.hooks.[N].id
    integer    hook id
  result.hooks.[N].issues_events
    boolean    是否触发issues_events事件
  result.hooks.[N].merge_requests_events
    boolean    是否触发merge_requests_events事件
  result.hooks.[N].note_events
    boolean    是否触发note_events事件
  result.hooks.[N].pipeline_events
    boolean    是否触发pipeline_events事件
  result.hooks.[N].project_id
    integer    仓库id
  result.hooks.[N].push_events
    boolean    是否触发push_events事件
  result.hooks.[N].repository_update_events
    boolean    是否触发repository_update_events事件
  result.hooks.[N].tag_push_events
    boolean    是否触发tag_push_events事件
  result.hooks.[N].wiki_page_events
    boolean    是否触发wiki_page_events事件
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "hooks": [
      {
        "created_at": "2021-11-09 16:35:15",
        "enable_ssl_verification": false,
        "id": 2111600786,
        "issues_events": false,
        "merge_requests_events": false,
        "note_events": false,
        "pipeline_events": false,
        "project_id": 2111615967,
        "push_events": true,
        "repository_update_events": false,
        "tag_push_events": false,
        "wiki_page_events": false
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
