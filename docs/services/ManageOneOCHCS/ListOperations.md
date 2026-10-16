# ListOperations

查询操作列表。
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
- 请求方式：`POST /rest/moautoops/v1/operations/operation-types/{{operationType}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operationType
    required    string    path    操作类型。可取值为：
    * custom  （自定义操作）
    * builtin（内置操作）
    * all（所有操作）
  --condition
    optional    string    body    分页排序条件。格式：sort::-updateTime|offset::0|limit::10
  --executePolicy
    optional    string    body    执行策略。可取值为：
    * all
    * enable
    * disable
  --name
    optional    string    body    操作名称。最大长度256。
  --packageName
    optional    string    body    包名，最大长度128。
  --privilege
    optional    string    body    权限。可取值为：
    * view
    * operation
  --resourceType
    optional    string    body    资源类型。可取值为：
    * all
    * host
  --status
    optional    string    body    状态。可取值为：
    * all （所有）
    * publish （已发布）
    * develop （未发布）
  --systemScope
    optional    string    body    系统范围，最大长度64。
  --updateUser
    optional    string    body    修改人。最大长度64。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListOperations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListOperations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": "value",
    "executePolicy": "value",
    "name": "value",
    "packageName": "value",
    "privilege": "value",
    "resourceType": "value",
    "status": "value",
    "systemScope": "value",
    "updateUser": "value"
  },
  "path": {
    "operationType": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListOperations --cli-profile=profileName --cli-jsonInput=request.json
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
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "name": "helloword",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "C5B72D1287354E738EF1F20731CE2A98",
      "name": "wypauto0901",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "2F2528B6B6404859973BB9E67B724B2A",
      "name": "dsd",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "25A98D62C29540B4812BF24ED9D3C66B",
      "name": "wyp0831",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    }
  ],
  "total": 4
}
```

## 常见错误码

该云服务暂无内置错误码数据。
