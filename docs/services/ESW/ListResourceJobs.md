# ListResourceJobs

查询租户指定资源相关的任务信息列表，COMPLETED表示任务已成功完成，RUNNING表示任务正在执行中，FAILED表示任务执行失败。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/l2cg/resources/{{resource_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --limit
    optional    integer    query    - 参数解释：分页查询每页返回的记录个数。
    - 约束限制：limit需要和marker配合使用，详细规则请见marker的参数说明。
    - 取值范围：0~2^31-1。
    - 默认取值：2000。
  --marker
    optional    string    query    - 参数解释：分页查询的起始资源ID，表示从指定资源的下一条记录开始查询。
    - 约束限制：marker需要和limit配合使用。
      - 若不传入marker和limit参数，查询结果返回第一页全部资源记录。
      - 若不传入marker参数，limit为10，查询结果返回第1~10条资源记录。
      - 若marker为第10条记录的资源ID，limit为10，查询结果返回第11~20条资源记录。
      - 若marker为第10条记录的资源ID，不传入limit参数，查询结果返回第11~2000条（limit默认值2000）资源记录。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 请求示例

```bash
hcloud ESW ListResourceJobs --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    - 参数解释：任务的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].name
    string    - 参数解释：当前任务的名称。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].status
    string    - 参数解释：任务状态。
    - 约束限制：不涉及。
    - 取值范围：
      - RUNNING：运行中
      - FAILED：失败
      - COMPLETED：已完成
    - 默认取值：不涉及。
  jobs.[N].begin_time
    string    - 参数解释：任务开始时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].end_time
    string    - 参数解释：任务结束时间。
    - 约束限制：
      - UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
      - 仅在任务状态为FAILED或者COMPLETED时可见
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].process
    string    - 参数解释：任务当前进度，以百分比展示。
    - 约束限制：仅在任务状态为RUNNING时可见。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].fail_reason
    string    - 参数解释：任务的失败原因。
    - 约束限制：仅在任务状态为FAILED时显示。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].resource_id
    string    - 参数解释：任务当前关联的资源ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].resource_name
    string    - 参数解释：任务当前关联的资源名称。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  jobs.[N].resource_type
    string    - 参数解释：任务当前关联的资源类型。
    - 约束限制：不涉及。
    - 取值范围：
      - instance：ESW实例
    - 默认取值：不涉及。
  jobs.[N].project_id
    string    - 参数解释：ESW实例所属项目ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.next_marker
    string    - 参数解释：当前页的最后一条记录，最后一页时无next_marker字段。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.previous_marker
    string    - 参数解释：分页查询起始的资源ID，为空时查询第一页。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  page_info.current_count
    integer    - 参数解释：当前页记录总数。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  request_id
    string    - 参数解释：请求的唯一标识。
    - 约束限制：UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": "2025-10-22T03:25:41",
      "end_time": "2025-10-22T03:25:43",
      "id": "25578d6b-7394-48fd-b647-3308c476cb6d",
      "name": "DeleteHAInstance",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "resource_id": "3bbe7af1-1355-4e41-9fee-721bd80de2ab",
      "resource_name": "esw-fee1",
      "resource_type": "instance",
      "status": "COMPLETED"
    },
    {
      "begin_time": "2025-10-22T03:23:13",
      "end_time": "2025-10-22T03:25:01",
      "fail_reason": "WaitCreateServerJobTask Failed",
      "id": "71c1c3fc-c2ab-4d78-8964-b38b270dcde8",
      "name": "CreateHAInstance",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "resource_id": "3bbe7af1-1355-4e41-9fee-721bd80de2ab",
      "resource_name": "esw-fee1",
      "resource_type": "instance",
      "status": "FAILED"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "25578d6b-7394-48fd-b647-3308c476cb6d"
  },
  "request_id": "f8ef8704d8eb6a13988a01f4e37307fc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
