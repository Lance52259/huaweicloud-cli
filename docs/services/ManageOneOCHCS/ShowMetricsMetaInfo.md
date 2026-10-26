# ShowMetricsMetaInfo

查询对应namespace下的指标。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/metrics-console"
```

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|30 次/分钟|
|TP50请求时延|3000 ms|
|TP99.9请求时延|8000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/metrics-console`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim.0
    required    string    query    指标的维度，为了兼容公有云CES接口，该字段支持传入。
  --namespace
    required    string    query    命名空间,如 SYS.ECS。
  --dim.1
    optional    string    query    指标的维度，目前最大支持3个维度。
  --dim.2
    optional    string    query    指标的维度，目前最大支持3个维度。
  --limit
    optional    string    query    单页的条目数，为了兼容公有云CES接口，该字段支持传入。
  --order
    optional    string    query    查询顺序，按指标名称排序，可取值：asc（升序），desc（降序）。
  --start
    optional    string    query    分页起始值，为了兼容公有云CES接口，该字段支持传入。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowMetricsMetaInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowMetricsMetaInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "dim.1": "value",
    "dim.2": "value",
    "limit": "value",
    "namespace": "value",
    "order": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowMetricsMetaInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "9886ce95-a319-468d-9e0d-2a3aae4937da"
        }
      ],
      "metric_name": "cpu_util",
      "name_en_us": "CPU Usage",
      "name_zh_cn": "CPU使用率",
      "namespace": "SYS.ECS",
      "unit": "%"
    },
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "9886ce95-a319-468d-9e0d-2a3aae4937da"
        }
      ],
      "metric_name": "mem_util",
      "name_en_us": "Memory Usage",
      "name_zh_cn": "内存使用率",
      "namespace": "SYS.ECS",
      "unit": "%"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
