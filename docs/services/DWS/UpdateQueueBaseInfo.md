# UpdateQueueBaseInfo

更新资源池基础信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues/{{queue_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DWS UpdateQueueBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateQueueBaseInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "workload_queue": {
      "short_query_concurrency_num": "string",
      "short_query_optimize": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS UpdateQueueBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
