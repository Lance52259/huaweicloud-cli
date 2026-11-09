# ShowV2EndpointsMetrics

Query endpoint CPU, MEM, NPU, GPU monitoring data. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_id
    required    string    path    **Parameter Description**: Endpoint ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --end_time
    required    integer    query    **Parameter Description**: End time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --metric_name
    required    string    query    **Parameter Description**: Metric name, can take multiple values, multiple values separated by commas.
    **Constraints**: 
      - aura_job：[[Endpoint monitoring metrics](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0075.html)](tag:HEC)[[Endpoint monitoring metrics](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0075.html)](tag:hws_hk)。
      - spark（SPARK_JOB / SPARK_SQL）：[[Endpoint monitoring metrics](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0067.html)](tag:HEC)[[Endpoint monitoring metrics](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0067.html)](tag:hws_hk)。
    **Value Range**: N/A.
    **Default Value**: N/A.
  --start_time
    required    integer    query    **Parameter Description**: Start time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --step
    required    integer    query    **Parameter Description**: Query time step.
    **Constraints**: N/A.
    **Value Range**: In seconds.
      - 60: One point per minute.
      - 3600: One point per hour.
      - 86400: One point per day.
    **Default Value**: 60。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowV2EndpointsMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowV2EndpointsMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowV2EndpointsMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].collection_time
    integer    **Parameter Description**: Data time (seconds).
    **Value Range**: N/A.
  data.[N].values.[N].metric_name
    string    **Parameter Description**: Metric name.
    **Value Range**: 
      - aura_job：[[Endpoint monitoring metrics](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0075.html)](tag:HEC)[[Endpoint monitoring metrics](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0075.html)](tag:hws_hk)。
      - spark（SPARK_JOB / SPARK_SQL）：[[Endpoint monitoring metrics](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0067.html)](tag:HEC)[[Endpoint monitoring metrics](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0067.html)](tag:hws_hk)。
  data.[N].values.[N].metric_value
    number    **Parameter Description**: Metric value.
    **Value Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
