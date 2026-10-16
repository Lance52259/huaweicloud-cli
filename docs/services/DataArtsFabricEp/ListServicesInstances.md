# ListServicesInstances

列举已部署的Service实例

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/services/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    optional    string    query    通过id检索Endpoint的参数
  --id
    optional    string    query    通过service Instance id检索，32~36位的英文、数字、短横组合
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    通过名字搜索Service Instance，支持模糊查询
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --order_by
    optional    string    query    排序方式，可选值：
    - ASC：正序排序
    - DESC: 倒序排序
  --sort_by
    optional    string    query    根据字段排序，可选值：
    - CREATE_TIME：创建时间
    - DURATION: 运行时间
  --source_id
    optional    string    query    Service ID或者Model ID
  --type
    optional    string    query    Service的类型，可选值：
    - PGSQL_SERVICE：DWS Pay-By-Query
    - LLM_MODEL：大语言模型
  --version_id
    optional    string    query    Service version ID或者Model version ID
  --visibility
    optional    string    query    可见性检索的参数，可选值为：
    - PRIVATE: 私有，用户自己创建的；
    - PUBLIC:公共，查询所有公共的，包括其他用户创建的；
    - 默认为空，不填表示不限制，则查出当前用户下的，包括PRIVATE和PUBLIC，不包括其他用户创建的。
```

## 请求示例

1. 执行 `hcloud DataArtsFabricEp ListServicesInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListServicesInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "source_id": "value",
    "type": "value",
    "version_id": "value",
    "visibility": "value"
  }
}
```

```bash
hcloud DataArtsFabricEp ListServicesInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
