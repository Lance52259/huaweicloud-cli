# ListWorkloadQueueUsers

获得资源池的绑定用户列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues/{{queue_name}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --queue_name
    required    string    path    **参数解释**：
    资源池名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud DWS ListWorkloadQueueUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListWorkloadQueueUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "queue_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DWS ListWorkloadQueueUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_res_code
    integer    **参数解释**：
    结果状态码。
    **取值范围**：
    不涉及。
  workload_res_str
    string    **参数解释**：
    结果描述。
    **取值范围**：
    不涉及。
  queue_name
    string    **参数解释**：
    队列名称。
    **取值范围**：
    不涉及。
  user_list.[N].user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  user_list.[N].occupy_resource_list.[N].resource_name
    string    **参数解释**：
    资源项名称。
    **取值范围**：
    不涉及。
  user_list.[N].occupy_resource_list.[N].resource_value
    integer    **参数解释**：
    资源属性数值。
    **取值范围**：
    不涉及。
  user_list.[N].occupy_resource_list.[N].value_unit
    string    **参数解释**：
    资源属性单位。
    **取值范围**：
    不涉及。
  user_list.[N].occupy_resource_list.[N].resource_description
    string    **参数解释**：
    资源附加描述。
    **取值范围**：
    不涉及。
  user_list.[N].exec_result
    integer    **参数解释**：
    执行结果。
    **取值范围**：
    不涉及。
  user_list.[N].exec_log
    string    **参数解释**：
    执行日志。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "queue_name": "rs1",
  "user_list": [
    {
      "exec_log": "2023-08-23 13:28:47.661892+00:00 UTC |INFO| start change stage.",
      "exec_result": 0,
      "occupy_resource_list": [
        {
          "resource_description": "",
          "resource_name": "memory_used",
          "resource_value": 0,
          "value_unit": "M"
        }
      ],
      "user_name": "user_batch"
    }
  ],
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
