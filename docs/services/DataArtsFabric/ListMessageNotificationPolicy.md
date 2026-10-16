# ListMessageNotificationPolicy

查询消息通知策略列表。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --message_type
    optional    string    query    消息类型。job:任务执行结果消息。
  --name_pattern
    optional    string    query    名称样式。支持模糊匹配，区分大小写
  --notify_type
    optional    string    query    消息类型。SUCCESS:成功通知；FAILED：失败通知
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
```

## 请求示例

1. 执行 `hcloud DataArtsFabric ListMessageNotificationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListMessageNotificationPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "message_type": "value",
    "name_pattern": "value",
    "notify_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsFabric ListMessageNotificationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
