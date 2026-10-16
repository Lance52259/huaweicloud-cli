# ListWorkflows

查询编排列表接口。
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
- 请求方式：`POST /rest/moautoops/v1/workflows/workflow-types/{{workflowType}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workflowType
    required    string    path    编排类型。可取值为：
    * custom  （自定义编排）
    * builtin（内置编排）
    * all（所有编排）
  --executePolicy
    optional    string    body    执行策略。可取值为：
    * all
    * enable
    * disable
  --id
    optional    string    body    编排id，最大值64。
  --limit
    optional    integer    body    每页显示条数，最大值1000。
  --name
    optional    string    body    编排名称，最大值256。
  --offset
    optional    integer    body    分页起始记录数。
  --packageName
    optional    string    body    包名，最大长度128。
  --privilege
    optional    string    body    权限。可取值为：
    * view
    * operation
  --sceneType
    optional    string    body    场景类型，最大值64。
  --sort
    optional    string    body    排序字段。可取字段为： 
    * name 
    * updateTime
  --status
    optional    string    body    状态。可取值为：
    * all （所有）
    * publish （已发布）
    * develop （未发布）
  --systemScope
    optional    string    body    系统范围，最大长度64。
  --updateUser
    optional    string    body    修改人。最大长度64。
  --userIdentity
    optional    string    body    编排用户id。
  --version
    optional    integer    body    版本号。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListWorkflows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListWorkflows --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "executePolicy": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "packageName": "value",
    "privilege": "value",
    "sceneType": "value",
    "sort": "value",
    "status": "value",
    "systemScope": "value",
    "updateUser": "value",
    "userIdentity": "value",
    "version": 1
  },
  "path": {
    "workflowType": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "workflows": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "name": "helloword_py",
      "status": "publish",
      "updateTime": 1535785658554
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
