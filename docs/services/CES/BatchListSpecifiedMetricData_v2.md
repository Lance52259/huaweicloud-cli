# BatchListSpecifiedMetricData

批量查询指标数据

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/batch-query-metric-data`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metric_dimension
    required    string    body    **参数解释**:
    资源维度信息, 多维度逗号分隔。
    **约束限制**:
    不涉及。
    **取值范围**:
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-/,。每个维度必须以字母开头，每个维度长度最短1，最长32，多个维度直接用,分隔。
    **默认取值**:
    不涉及。
  --metric_name
    required    string    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为64。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --namespace
    required    string    body    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  --from
    optional    integer    body    **参数解释**:
    查询监控数据的开始时间，格式为时间戳, 单位毫秒。
    **约束限制**:
    from必须小于to, to和from的时间间隔必须在5分钟内。
    **取值范围**:
    毫秒级时间戳为[1111111111111,9999999999999]
    **默认取值**:
    不涉及。
  --limit
    optional    integer    body    **参数解释**:
    分页大小。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值为1，最大值为1000。
    **默认取值**:
    100。
  --offset
    optional    integer    body    **参数解释**:
    分页偏移量。默认值为 0，后续传值根据前一次请求返回结果中的 `data_points` 数组长度进行累加。若某次查询结果为空，则表示已获取全量的指标数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值为0，最大值为9999999。
    **默认取值**:
    0。
  --to
    optional    integer    body    **参数解释**:
    查询监控数据的结束时间，格式为时间戳, 单位毫秒。
    **约束限制**:
    from必须小于to, to和from的时间间隔必须在5分钟内。
    **取值范围**:
    毫秒级时间戳为[1111111111111,9999999999999]
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES BatchListSpecifiedMetricData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchListSpecifiedMetricData/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "from": 1732071600000,
    "limit": 0,
    "metric_dimension": "instance_id,disk",
    "metric_name": "cpu_usage",
    "namespace": "AGT.ECS",
    "offset": 0,
    "to": 1732071900000
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES BatchListSpecifiedMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespace
    string    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
  metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。
  metric_dimension
    string    **参数解释**:
    资源维度, 多维度逗号分隔。
    **取值范围**:
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-/,。每个维度必须以字母开头，每个维度长度最短1，最长32，多个维度直接用,分隔。
  data_points.[N].dimensions.[N].name
    string    **参数解释**：
    资源维度名称
    **取值范围**：
    最小长度1，最大长度32
  data_points.[N].dimensions.[N].value
    string    **参数解释**：
    资源维度值
    **取值范围**：
    最小长度1，最大长度256
  data_points.[N].dimensions.[N].origin_value
    string    **参数解释**：
    实际维度信息。
    **取值范围**：
    字符串长度在 1 到 1024 之间。
  data_points.[N].timestamp
    integer    **参数解释**：
    指标采集时间
    **取值范围**：
    最小值为0
  data_points.[N].value
    number    **参数解释**：
    指标值
    **取值范围**：
    不涉及
  data_points.[N].unit
    string    **参数解释**：
    数据的单位。   
    **取值范围**：
    长度为[0,32]个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_points": [
    {
      "dimensions": [
        {
          "name": "disk",
          "origin_value": "vda",
          "value": "2e84018fc8b4484b94e89aae212fe615"
        },
        {
          "name": "instance_id",
          "value": "57259492-54c8-475c-8bff-1c3c60d9ed4e"
        }
      ],
      "timestamp": 1731574202332,
      "unit": "Byte/s",
      "value": 4232.53
    },
    {
      "dimensions": [
        {
          "name": "disk",
          "origin_value": "vda",
          "value": "2e84018fc8b4484b94e89aae212fe615"
        },
        {
          "name": "instance_id",
          "value": "8f3058e2-64aa-42d7-ba68-9df1cee811db"
        }
      ],
      "timestamp": 1731574206166,
      "unit": "Byte/s",
      "value": 17885.87
    }
  ],
  "metric_dimension": "instance_id,disk",
  "metric_name": "disk_agt_write_bytes_rate",
  "namespace": "AGT.ECS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
