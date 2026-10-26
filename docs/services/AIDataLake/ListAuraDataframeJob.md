# ListAuraDataframeJob

查询Aura Dataframe Job列表。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-dataframe-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_id
    optional    string    query    **参数解释**：端点ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页数量。
    **约束限制**：不涉及。
    **取值范围**：长度为1~100。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页偏移。
    **约束限制**：不涉及。
    **取值范围**：长度为0~100。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：作业状态。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListAuraDataframeJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListAuraDataframeJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListAuraDataframeJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "2026-07-28T10:00:00Z",
      "create_user": {
        "id": "user-001",
        "name": "analyst"
      },
      "id": "job-12345678",
      "name": "my-dataframe-job",
      "start_time": "2026-07-28T10:01:00Z",
      "status": "RUNNING"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
