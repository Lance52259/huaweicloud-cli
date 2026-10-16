# ListHcsRelationMappings

查询资源借出方与资源借用方ID。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET
"https://{endpoint}/rest/vdc/v3.2/federation-hcs/relations?type=vdc&local_id=xxx&remote_id=xxx"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/federation-hcs/relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    string    query    类型。取值范围，vdc、project、user、group、project-name、all-project、eps。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到500，默认为20。
  --local_id
    optional    string    query    资源借用方ID。
  --remote_id
    optional    string    query    资源借出方ID。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListHcsRelationMappings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListHcsRelationMappings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "local_id": "value",
    "remote_id": "value",
    "start": 1,
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListHcsRelationMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "relations": [
    {
      "local_id": "a6c903fbb62847c3a1b8d3f7feb9a67e",
      "remotes": [
        {
          "account_id": "2a86ef62-7fbe-462c-88eb-2b0286cfa632",
          "domain_name": "guijie_137_gnvt",
          "remote_id": "872af262f69f49908425744d7e7387f0"
        }
      ]
    },
    {
      "local_id": "b13b3cd7e976443981738d23bd8e065f",
      "remotes": [
        {
          "account_id": "2a86ef62-7fbe-462c-88eb-2b0286cfa632",
          "domain_name": "guijie_137_gnvt",
          "remote_id": "d664d03fb61f419da88d6fefef099cab"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
