# ListJobs

列举作业。列举工作空间下的作业，分页返回。支持按作业类型、名称、id、端点等信息查询，接口分页返回作业列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --create_by_me
    optional    boolean    query    是否由我创建的作业。
    默认为null，即返回租户下所有子用户的作业；
    True: 只返回当前子用户的作业；
    False: 返回租户下所有子用户的作业；
  --endpoint_id
    optional    string    query    通过id检索Endpoint的参数
  --id
    optional    string    query    通过作业id检索
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    通过名字搜索作业
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --order_by
    optional    string    query    排序方式，可选值如下：
    ASC : 递增排序
    DESC: 递减排序，默认值
  --sort_by
    optional    string    query    指定排序字段，可选值为：
    CREATE_TIME：创建时间，默认值
    UPDATE_TIME：更新时间
    NAME: 服务名称
  --type
    optional    string    query    通过类型检索
```

## 请求示例

1. 执行 `hcloud DataArtsFabric ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_by_me": true,
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsFabric ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
