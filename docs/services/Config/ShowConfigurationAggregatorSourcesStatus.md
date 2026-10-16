# ShowConfigurationAggregatorSourcesStatus

查询指定资源聚合器聚合帐号的状态信息，状态包括验证源帐号和聚合器帐号之间授权的信息。如果失败，状态包含相关的错误码或消息。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/aggregator-sources-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --aggregator_id
    required    string    path    资源聚合器ID。
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --update_status
    optional    string    query    聚合帐号的状态。
```

## 请求示例

1. 执行 `hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "aggregator_id": "value",
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "update_status": "value"
  }
}
```

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregated_source_statuses": [
    {
      "last_error_code": null,
      "last_error_message": null,
      "last_update_status": "SUCCEEDED",
      "last_update_time": "2020-01-18T10:49:12.442+08:00",
      "source_id": "3fd23817bd85480e8dc4f520075de348",
      "source_name": "demo",
      "source_type": "ACCOUNT"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
