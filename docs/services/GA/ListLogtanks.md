# ListLogtanks

查询云日志列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    资源ID。
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
  --resource_ids.[N]
    optional    array<string>    query    资源ID列表。
  --resource_type
    optional    string    query    云日志的资源类型。
    取值范围：
    LISTENER：监听器
  --status
    optional    string    query    配置状态，可选范围:
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
```

## 请求示例

1. 执行 `hcloud GA ListLogtanks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListLogtanks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "resource_ids.[N]": [
      "value1"
    ],
    "resource_type": "value",
    "status": "value"
  }
}
```

```bash
hcloud GA ListLogtanks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logtanks": [
    {
      "created_at": "2019-01-08T01:21:37Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "log_group_id": "0b43cca4-a11a-4444-8ac5-2feee53a48ab",
      "log_stream_id": "43afe287-2a2d-4bf2-a67d-8a027b9ed80c",
      "project_id": "644056c6947343d498427218e271b545",
      "resource_id": "78d425da-4d5f-422f-b13b-40aa3f49bc55",
      "resource_type": "LISTENER",
      "status": "ACTIVE",
      "updated_at": "2019-01-08T01:21:37Z"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
