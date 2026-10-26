# ExportTopRiskInstances

导出TOP风险实例列表，支持查看最近24小时数据。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/top-risk`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --datastore_type
    required    string    query    数据库类型。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --metric_code
    optional    string    query    指标码
  --num
    optional    integer    query    返回TOP风险实例数量。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ExportTopRiskInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportTopRiskInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "metric_code": "value",
    "num": 1,
    "start_at": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ExportTopRiskInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_risk_info.[N].instance_id
    string    实例id。
  top_risk_info.[N].instance_name
    string    实例名称。
  top_risk_info.[N].node_id
    string    节点ID。
  top_risk_info.[N].metric_names.[N]
    array<string>    指标名称。
  top_risk_info.[N].metric_values.[N]
    array<number>    指标值,单位%。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_risk_info": [
    {
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "instance_name": "rds-sql-勿删1",
      "metric_names": [],
      "metric_values": [],
      "node_id": "1a6bf163753d4c9b925b7d402c001a2eno01"
    },
    {
      "instance_id": "3d180b532b6146eb91ec48ba4267b765in01",
      "instance_name": "rds-acc1",
      "metric_names": [],
      "metric_values": [],
      "node_id": "fd340a4c1d9046ffb5c7e8c2b939e34ano01"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
