# ListRelations

查询指定资源类型的所有关系信息

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/classes/{{className}}/relations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型标识。
  --includeSource
    optional    boolean    query    是否包括源端关系，默认值false
  --includeTarget
    optional    boolean    query    是否包括目的端关系，默认值false
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListRelations --cli-profile=profileName --className=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objList": [
    {
      "cardinality": 2,
      "name": "M_ResourcePoolContainsAzone",
      "preset": true,
      "sourceClassName": "SYS_ResourcePool",
      "sourceRemark": {
        "en_US": "Contains",
        "zh_CN": "包含"
      },
      "sourceReportAttrName": null,
      "targetClassName": "SYS_Azone",
      "targetRemark": {
        "en_US": "Is contained in",
        "zh_CN": "属于"
      },
      "targetReportAttrName": null
    },
    {
      "cardinality": 2,
      "name": "M_RoomContainsRack",
      "preset": true,
      "sourceClassName": "SYS_Room",
      "sourceRemark": {
        "en_US": "Contains",
        "zh_CN": "包含"
      },
      "sourceReportAttrName": null,
      "targetClassName": "SYS_Rack",
      "targetRemark": {
        "en_US": "Is located in",
        "zh_CN": "位于"
      },
      "targetReportAttrName": null
    }
  ],
  "totalNum": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
