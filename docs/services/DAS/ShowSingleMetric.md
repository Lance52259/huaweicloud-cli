# ShowSingleMetric

Query Single Metric New

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/tenant-panel/multi-nodes/single-metric`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    body    结束时间（Unix timestamp，毫秒）
  --instance_infos.[N].datastore_type
    required    string    body    数据库类型
  --instance_infos.[N].node_infos.[N].instance_id
    required    string    body    实例ID
  --instance_infos.[N].node_infos.[N].node_ids.[N]
    required    array<string>    body    节点ID列表
  --metric_name
    required    string    body    指标名称
  --start_at
    required    integer    body    开始时间（Unix timestamp，毫秒）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ShowSingleMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSingleMetric --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_at": 1736403967049,
    "instance_infos": [
      {
        "datastore_type": "MySQL",
        "node_infos": [
          {
            "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
            "node_ids": [
              {}
            ]
          }
        ]
      }
    ],
    "metric_name": "mem_usage",
    "start_at": 1736402167049
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ShowSingleMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    指标名称
  unit
    string    单位
  metrics.[N].instance_id
    string    实例ID
  metrics.[N].node_id
    string    节点ID
  metrics.[N].series.[N]
    array<number>    指标值
  metrics.[N].timestamps.[N]
    array<integer>    时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_name": "string",
  "metrics": [
    {
      "instance_id": "string",
      "node_id": "string",
      "series": [
        0
      ],
      "timestamps": [
        0
      ]
    }
  ],
  "unit": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
