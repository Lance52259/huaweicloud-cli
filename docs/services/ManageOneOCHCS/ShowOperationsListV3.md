# ShowOperationsListV3

查询操作列表V3。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v3/operations/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    单页数据量，最大1000，默认值为10。
  --offset
    optional    integer    query    偏移量，默认为0。
  --sortBy
    optional    string    query    排序字段，当前支持name、updateTime。
  --sortOrder
    optional    string    query    排序顺序。可取值为：
    * desc  （降序）
    * asc（升序）
  --operationType
    required    string    body    操作类型。可取值为：
    * custom  （自定义操作）
    * builtin（内置操作）
    * all（所有操作）
  --cloudService
    optional    string    body    云服务标识。
  --execEnv
    optional    string    body    脚本执行环境。可取值为：
    * remote  （远程主机）
    * local（本地执行）
    * all（所有操作）
  --lastModifiedBy
    optional    string    body    最后修改人。
  --name
    optional    string    body    操作名称。
  --packageName
    optional    string    body    包名称。
  --status
    optional    string    body    发布状态。可取值为：
    * all （所有）
    * published （已发布）
    * unpublished （未发布）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowOperationsListV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowOperationsListV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudService": "value",
    "execEnv": "value",
    "lastModifiedBy": "value",
    "name": "value",
    "operationType": "value",
    "packageName": "value",
    "status": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowOperationsListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operations": [
    {
      "cloudService": "ManageOn",
      "cloudServiceVersion": "1.0",
      "execEnv": "remote",
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "lastModifiedBy": "bss_adm",
      "lastModifiedTime": 1704197643000,
      "name": "helloword",
      "operationType": "builtin",
      "packageName": "demo",
      "packageVersion": "1.0",
      "status": "published",
      "userIdentity": "mo_es_allocation_shard",
      "version": 0
    },
    {
      "cloudService": "ManageOn",
      "cloudServiceVersion": "1.0",
      "execEnv": "remote",
      "id": "0F46116056654CFEB2496AFEC21D1B29",
      "lastModifiedBy": "bss_adn",
      "lastModifiedTime": 1704197643001,
      "name": "helloword",
      "operationType": "builtin",
      "packageName": "demo",
      "packageVersion": "1.0",
      "status": "published",
      "userIdentity": "mo_es_allocation_shard",
      "version": 0
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
