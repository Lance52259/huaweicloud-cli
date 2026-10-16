# ShowIndicatorsByObjType

获取监控对象类型支持的监控指标。

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99.9%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1 min|
  |吞吐量|80 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/performance/v1/mgr-svc/obj-types/{{obj-type-id}}/indicators`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --obj-type-id
    required    integer    path    监控对象类型标识。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowIndicatorsByObjType --cli-profile=profileName --obj-type-id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "indicator_ids": [
      281479271743489,
      281479271743490,
      281479271743491,
      281479271743492,
      281479271809025,
      281479271809026
    ]
  },
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## 常见错误码

该云服务暂无内置错误码数据。
