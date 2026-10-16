# ListCustomChanges

查询用户扩展资源类型变更记录。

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
- 请求方式：`GET /rest/cmdb/v2/changes/custom`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --objType
    required    string    query    具体的扩展资源类型，是用户自定义的，非基础资源，如高阶资源等。
  --dateTime
    optional    integer    query    操作时间戳，开始时间。默认值0
  --pageNo
    optional    integer    query    页码，默认值1
  --pageSize
    optional    integer    query    页大小，默认值20，最大值100
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListCustomChanges --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListCustomChanges --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "dateTime": 1,
    "objType": "value",
    "pageNo": 1,
    "pageSize": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListCustomChanges --cli-profile=profileName --cli-jsonInput=request.json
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
      "dateTime": 15541009164512,
      "id": "173F7B48C4C14E709ACC086B39073506",
      "objId": null,
      "objType": "Custom_Type",
      "operation": "cmdb.instance.add"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
