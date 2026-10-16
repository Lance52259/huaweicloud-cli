# AddMetricData

该接口用于向服务端添加一条或多条监控数据。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/ams/report/metricdata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].collect_time
    optional    integer    body    数据收集时间支持过去1天和未来半小时范围内的数据上报。数据收集时间需要满足：
    
    当前UTC时间减去collect_time小于等于24小时或者collect_time减去当前UTC时间小于等于30分钟。
    
    若数据上报时间早于当天8点，则指标监控页面只显示当天8点后的数据。取值范围： UNIX时间戳，单位毫秒。
  --[N].metric.dimensions.[N].name
    optional    string    body    维度名称。
  --[N].metric.dimensions.[N].value
    optional    string    body    维度取值。
  --[N].metric.namespace
    optional    string    body    指标命名空间。
    namespace中不允许存在":"符号，取值范围格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，总长度最短为3，最大为32，service不能为“PAAS”。
  --[N].values.[N].metric_name
    optional    string    body    指标名称。长度1~255。
  --[N].values.[N].type
    optional    string    body    数据的类型。取值范围只能是"int"或"float"。
  --[N].values.[N].unit
    optional    string    body    数据的单位。长度不超过32个字符。
  --[N].values.[N].value
    optional    number    body    指标数据的值。取值范围有效的数值类型。
```

## 请求示例

1. 执行 `hcloud AOM AddMetricData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM AddMetricData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collect_time": 1,
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "namespace": "value"
    },
    "values": [
      {
        "metric_name": "value",
        "type": "value",
        "unit": "value",
        "value": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM AddMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorCode
    string    响应码。
  errorMessage
    string    响应信息描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
