# ExportInstanceListNew

导出实例列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/export-instance-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_group
    required    string    body    数据库引擎类型
  --engine_type
    required    string    body    数据库引擎类型
  --instance_status
    required    string    body    实例状态，取值范围：normal（正常）、abnormal（异常）、metricAbnormal（指标异常）、dataDiskFull（磁盘不足）、all（所有）
  --metric_names.[N]
    optional    array<string>    body    指标名称
  --order_value
    optional    string    body    排序条件
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ExportInstanceListNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportInstanceListNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "engine_group": "mysql",
    "engine_type": "mysql",
    "instance_status": "normal",
    "metric_names": [
      {}
    ],
    "order_value": "cpu_usage"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ExportInstanceListNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    导出的实例总数
  instance_infos.[N].instance_id
    string    实例ID
  instance_infos.[N].instance_name
    string    实例名称
  instance_infos.[N].instance_status
    string    实例状态
  instance_infos.[N].metrics.{*}
    number    指标信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
