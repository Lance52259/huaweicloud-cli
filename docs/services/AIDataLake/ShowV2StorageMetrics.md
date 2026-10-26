# ShowV2StorageMetrics

查询存储监控数据。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/storages/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --[N].end_time
    required    integer    body    **参数解释**：结束时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --[N].filter
    required    string    body    **参数解释**：数据聚合的方式。 
    **约束限制**：不涉及。
    **取值范围**：
      - average：平均值。
      - variance：方差。
      - min：最小值。
      - max：最大值。
      - sum：求和。
    **默认取值**：average。
  --[N].metrics.[N]
    required    array<string>    body    **参数解释**：指标数据。
    **约束限制**：包含的指标数据对象个数为1~10。
  --[N].start_time
    required    integer    body    **参数解释**：开始时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --[N].step
    required    integer    body    **参数解释**：查询时间步长。
    **约束限制**：不涉及。
    **取值范围**：单位秒。
      - 60：每分钟一个点。
      - 3600：每1小时一个点。
      - 86400：每天一个点。
    **默认取值**：60。
  --[N].storage_id
    required    string    body    **参数解释**：存储资源ID。
    **取值范围**：长度为1~64的英文字符、数字和中划线的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowV2StorageMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowV2StorageMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1,
    "filter": "value",
    "metrics": [
      {}
    ],
    "start_time": 1,
    "step": 1,
    "storage_id": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowV2StorageMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
