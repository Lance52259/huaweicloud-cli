# ShowInspectionStatistics

查询巡检作业统计信息接口用于获取指定巡检任务的统计数据，包括任务完成情况、执行结果等。该接口适用于以下场景：用户需要监控巡检任务的整体执行情况、分析任务完成率或查看历史统计数据。使用该接口的前提条件是巡检作业已存在且用户具有管理员权限。调用该接口后，用户将获得巡检作业的统计信息，便于进一步分析或处理。若巡检作业不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/inspection-jobs/{{job_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
  --inspection_type
    required    string    query    **参数解释**：巡检类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowInspectionStatistics --cli-profile=profileName --project_id=value --job_id=value --inspection_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  abnormal_item_total
    integer    **参数解释**：异常巡检项总数。
    **取值范围**：[0,1000]。
  item_category_statistic.[N].abnormal_item_total
    integer    **参数解释**：结果异常的巡检项数量。
    **取值范围**：[0,1000]。
  item_category_statistic.[N].category
    string    **参数解释**：巡检类目。
    **取值范围**：
      - HOST_CONFIG_STATUS：主机配置和状态
      - NPU_HEALTH_CHECK：NPU健康检查
      - NPU_PERFORMANCE：NPU性能诊断
      - NPU_STRESS_TEST：NPU压测
      - NETWORK_STRESS_TEST：网络压测
  item_category_statistic.[N].category_name
    string    **参数解释**：巡检类目名称。
    **取值范围**：[0,50]。
  item_category_statistic.[N].item_total
    integer    **参数解释**：巡检项总数。
    **取值范围**：[0,1000]。
  item_category_statistic.[N].message
    string    **参数解释**：巡检异常信息。
    **取值范围**：[0,500]。
  item_total
    integer    **参数解释**：巡检项总数。
    **取值范围**：[0,1000]。
  node_total
    integer    **参数解释**：节点总数。
    **取值范围**：[0,500000]。
  abnormal_node_total
    integer    **参数解释**：异常节点数量。
    **取值范围**：[0,500000]。
  node_message
    string    **参数解释**：节点异常原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_item_total": 0,
  "abnormal_node_total": 0,
  "item_category_statistic": [
    {
      "abnormal_item_total": 0,
      "category": "HOST_CONFIG_STATUS",
      "category_name": "主机配置及状态",
      "item_total": 0,
      "message": "异常原因"
    }
  ],
  "item_total": 0,
  "node_message": "string",
  "node_total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "resource not found",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
