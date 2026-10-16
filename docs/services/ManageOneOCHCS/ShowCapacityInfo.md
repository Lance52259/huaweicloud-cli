# ShowCapacityInfo

获取指定逻辑层级的云服务容量信息

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99.9%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|1200 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/capacity/v1/capbase/cloudservice/resource-capacity`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --index
    required    string    query    云服务索引
  --locationType
    required    string    query    逻辑层级
  --locationId
    optional    string    query    逻辑层级ID，不传则查询当前层级所有
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCapacityInfo --cli-profile=profileName --index=value --locationType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "data": [
    {
      "locationId": "locationId",
      "locationName": "locationName",
      "metrics": [
        {
          "metricName": "metric1",
          "physicalLeft": "50 TB",
          "physicalRatio": "50 %",
          "physicalTotal": "100 TB",
          "physicalUsed": "50 TB"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
