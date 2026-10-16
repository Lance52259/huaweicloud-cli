# UpdateQueueBaseInfo

更新资源池基础信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues/{{queue_name}}`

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
  --workload_queue.short_query_concurrency_num
    optional    string    body    **参数解释**：
    工作负载队列短查询并发数。
    **约束限制**：
    不涉及。
    **取值范围**：
    -1以上，-1表示不限制。
    **默认取值**：
    -1
  --workload_queue.short_query_optimize
    optional    string    body    **参数解释**：
    工作负载队列短查询加速开关。
    **约束限制**：
    不涉及。
    **取值范围**：
    - on：开启
    - off：关闭
    
    **默认取值**：
    on
```

## 请求示例

1. 执行 `hcloud DWS UpdateQueueBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateQueueBaseInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "workload_queue": {
      "short_query_concurrency_num": "value",
      "short_query_optimize": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DWS UpdateQueueBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_res_code
    integer    **参数解释**：
    响应编码。
    **取值范围**：
    不涉及。
  workload_res_str
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
