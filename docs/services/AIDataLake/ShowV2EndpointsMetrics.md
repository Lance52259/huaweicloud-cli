# ShowV2EndpointsMetrics

查询端点CPU、MEM、NPU、GPU监控数据。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_id
    required    string    path    **参数解释**：端点ID，可通过[查询端点列表](ListV2Endpoints.xml)获取端点ID。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --end_time
    required    integer    query    **参数解释**：结束时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --metric_name
    required    string    query    **参数解释**：指标名称，可以取值多个，多个值用逗号分隔。
    **约束限制**：
      - aura_job：[[端点监控指标](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0075.html)](tag:HEC)[[端点监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0075.html)](tag:hws_hk)。
      - spark（SPARK_JOB / SPARK_SQL）：[[端点监控指标](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0067.html)](tag:HEC)[[端点监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0067.html)](tag:hws_hk)。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --start_time
    required    integer    query    **参数解释**：开始时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --step
    required    integer    query    **参数解释**：查询时间步长。
    **约束限制**：不涉及。
    **取值范围**：单位秒。
      - 60：每分钟一个点。
      - 3600：每1小时一个点。
      - 86400：每天一个点。
    **默认取值**：60。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowV2EndpointsMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowV2EndpointsMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "endpoint_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "metric_name": "value",
    "start_time": 1,
    "step": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowV2EndpointsMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].collection_time
    integer    **参数解释**：数据时间（秒）。
    **取值范围**：不涉及。
  data.[N].values.[N].metric_name
    string    **参数解释**：指标名称。
    **取值范围**：监控指标与端点引擎类型相关，具体支持的指标如下：
      - aura_job类型端点支持的指标参见：[[端点监控指标](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0075.html)](tag:HEC)[[端点监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0075.html)](tag:hws_hk)。
      - spark（SPARK_JOB / SPARK_SQL）类型端点支持的指标参见：[[端点监控指标](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0067.html)](tag:HEC)[[端点监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0067.html)](tag:hws_hk)。
  data.[N].values.[N].metric_value
    number    **参数解释**：指标值。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "collection_time": 1781589000,
      "values": [
        {
          "metric_name": "CPU_RATE",
          "metric_value": 0.5
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
