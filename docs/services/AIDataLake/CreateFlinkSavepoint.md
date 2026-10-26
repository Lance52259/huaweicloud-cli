# CreateFlinkSavepoint

为运行中的Flink作业触发Savepoint，用于保存作业当前状态。此接口为异步接口，响应仅表示快照创建请求已接收，快照实际生成状态可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)接口查询。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/flink-savepoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：作业快照的描述信息。
    **约束限制**：不涉及。
    **取值范围**：0~512个字符。
    **默认取值**：不涉及。
  --drain_mode_enabled
    optional    boolean    body    **参数解释**：是否启用Drain模式。启用后，触发Savepoint前将先发送Watermark到所有算子以触发窗口计算完成，然后再保存状态快照。
    **约束限制**：不涉及。
    **取值范围**：
      - true：启用Drain模式。
      - false：不启用Drain模式。
    **默认取值**：false。
  --format
    optional    string    body    **参数解释**：Savepoint存储格式。
    **约束限制**：不涉及。
    **取值范围**：
      - NATIVE：原生格式，兼容Flink内部状态。
      - CANONICAL：通用格式，可跨版本使用。
    **默认取值**：NATIVE。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateFlinkSavepoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateFlinkSavepoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "drain_mode_enabled": true,
    "format": "value"
  },
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateFlinkSavepoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "savepoint_id": "019f68a2-5e11-xxxx-xxxx-6e670d65ab03"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
