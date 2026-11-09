# AddMetricNotifyRule

新增对应指标的通知规则;对应指标满足相应的规则条件时发送通知
同一指标的规则不允许重复;
统计指标名称，目前仅支持固定值：desktop_idle_duration
  * `desktop_idle_duration` -  桌面空闲时长, 仅允许设置 '>=' 阈值
注：需先为云服务添加委托授权，否则无法正常发送通知到SMN

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/statistics/notify-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --comparison_operator
    required    string    body    统计指标对应的统计值和threshold进行比较的条件
    * `>=` -  统计指标大于等于threshold时触发
    * `>` -   统计指标大于threshold时触发
    * `=` -  统计指标等于threshold时触发
    * `<=` -  统计指标小于等于threshold时触发
    * `<` -  统计指标小于threshold时触发
  --enable
    required    boolean    body    启禁用规则 true:启用 false:禁用。
  --metric_name
    required    string    body    统计指标名称，目前仅支持固定值：desktop_idle_duration
    同一指标的规则不允许重复
    * `desktop_idle_duration` -  桌面空闲时长, 仅允许设置 '>=' threshold
  --notify_object
    required    string    body    通知对象;smn的主题urn。
  --interval
    optional    integer    body    触发通知后；下次通知的间隔时间;默认每天一次
  --threshold
    optional    integer    body    规则配置-阈值(天)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace AddMetricNotifyRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddMetricNotifyRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "comparison_operator": "\u003e=",
    "enable": true,
    "interval": 1,
    "metric_name": "desktop_idle_duration",
    "notify_object": "urn:smn:REGION_ID:XXX-XXX-XXX:topicName",
    "threshold": 30
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace AddMetricNotifyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    规则ID。
  metric_name
    string    统计指标名称，目前仅支持固定值：desktop_idle_duration
    * `desktop_idle_duration` -  桌面空闲时长
  threshold
    integer    统计持续周期(天)。
  comparison_operator
    string    统计指标对应的统计值和threshold进行比较的条件
    * `>=` -  统计指标大于等于threshold时触发
    * `>` -   统计指标大于threshold时触发
    * `=` -  统计指标等于threshold时触发
    * `<=` -  统计指标小于等于threshold时触发
    * `<` -  统计指标小于threshold时触发
  interval
    integer    触发通知后；下次通知的间隔时间;默认每天一次
  enable
    boolean    启禁用规则 true:启用 false:禁用。
  notify_object
    string    通知对象;smn的主题urn。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "comparison_operator": "",
  "enable": true,
  "interval": 1,
  "metric_name": "desktop_idle_duration",
  "notify_object": "urn:smn:REGION_ID:XXX-XXX-XXX:topicName",
  "rule_id": "xxxx-xxxx-xxxx",
  "threshold": 30
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
