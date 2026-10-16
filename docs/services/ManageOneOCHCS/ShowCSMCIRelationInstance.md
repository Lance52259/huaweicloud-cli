# ShowCSMCIRelationInstance

查询单个资源关系的实例。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/instances/relations/{{relationName}}/{{instanceId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instanceId
    required    string    path    资源关系实例ID。
  --relationName
    required    string    path    资源关系名称。
  --contentSelector
    optional    string    query    要返回的字段，默认返回所有字段，格式：["attr1","attr2"]。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCSMCIRelationInstance --cli-profile=profileName --instanceId=value --relationName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "477358DD0E473C49BD7E0B739233E959",
  "last_Modified": 1584430633176,
  "relation_Id": 1036,
  "relation_Name": "M_VMUsesFlavor",
  "source_Instance_Id": "477358DD0E473C49BD7E0B739233E959",
  "target_Instance_Id": "73B12DAC36CC35CBA8E4D319E1E33359"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
