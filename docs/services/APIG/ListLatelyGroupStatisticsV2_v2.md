# ListLatelyGroupStatisticsV2

根据API分组的编号查询该分组下所有API被调用的总次数，统计周期为1分钟。查询范围一小时以内，一分钟一个样本，其样本值为一分钟内的累计值。
> 为了安全起见，在服务器上使用curl命令调用接口查询信息后，需要清理历史操作记录，包括但不限于“~/.bash_history”、“/var/log/messages”（如有）。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/statistics/group/latest`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --group_id
    required    string    query    API分组的编号
```

## 请求示例

```bash
hcloud APIG ListLatelyGroupStatisticsV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  msg
    string    返回消息
  start_time
    integer    开始时间的UTC的时间戳
  end_time
    integer    截止时间的UTC的时间戳
  list.[N]
    array<string>    统计指标的数据结构结构体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "APIG.0000",
  "end_time": 1595578080,
  "list": [
    {
      "avg_latency": 4.14,
      "current_minute": 1595576640,
      "group_id": "d0fc4e40b7d1492cba802f667c7c7226",
      "input_throughput": 1071,
      "max_latency": 14,
      "output_throughput": 3790,
      "provider": "73d69ae0cfcf460190522d06b60f05ad",
      "register_time": "2020-07-24 15:44:56",
      "req_count": 7,
      "req_count2xx": 0,
      "req_count4xx": 6,
      "req_count5xx": 1,
      "req_count_error": 7,
      "req_time": "2020-07-24 15:44:00"
    },
    {
      "avg_latency": 3.67,
      "current_minute": 1595577900,
      "group_id": "d0fc4e40b7d1492cba802f667c7c7226",
      "input_throughput": 915,
      "max_latency": 6,
      "output_throughput": 2763,
      "provider": "73d69ae0cfcf460190522d06b60f05ad",
      "register_time": "2020-07-24 16:05:12",
      "req_count": 6,
      "req_count2xx": 3,
      "req_count4xx": 0,
      "req_count5xx": 3,
      "req_count_error": 3,
      "req_time": "2020-07-24 16:05:00"
    }
  ],
  "start_time": 1595574540
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group d0fc4e40b7d1492cba802f667c7c7226 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
