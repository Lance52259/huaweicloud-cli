# ListJobs

用于查询实例复制、实例升级等异步接口任务列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --begin_time
    optional    string    query    **参数解释**：查询任务的开始时间大于等于传入时间的任务。格式：yyyy-MM-dd'T'HH:mm:ss
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --error_code
    optional    string    query    **参数解释**：任务的错误码。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --job_id
    optional    string    query    **参数解释**：任务ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --job_type
    optional    string    query    **参数解释**：任务类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - UPGRADE：升级独享型实例任务
    - UPGRADE_INIT：升级独享型实例初始化任务，仅在子任务中出现。
    - UPGRADE_TRAFFIC_SWITCH：升级独享型实例切流任务，仅在子任务中出现。
    - UPGRADE_COMPLETE：升级独享型实例切流完成后处理任务，仅在子任务中出现。
    - cloneLoadbalancer：复制负载均衡器任务。
    - cloneListener：复制监听器任务。
    - batchCreateV2Loadbalancer：批量创建共享型负载均衡器任务。
    - batchCreateV3Loadbalancer：批量创建独享型负载均衡器任务。
    - batchDeleteLoadbalancer：批量删除负载均衡器任务。
    - batchDeleteListener：批量删除监听器任务。
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --resource_id
    optional    string    query    **参数解释**：资源ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --status
    optional    string    query    **参数解释**：任务状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - INIT：初始状态。
    - RUNNING：任务处理中。
    - FAIL：任务处理失败。
    - SUCCESS：任务处理成功。
    - ROLLBACKING：任务正在回退。
    - COMPLETE：任务完成。
    - ROLLBACK_FAIL：回退失败。
    - CANCEL：已取消。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListJobs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListJobs/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "error_code": "value",
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "resource_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud ELB ListJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N]
    array<string>    **参数解释**：实例复制等异步任务信息。
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": "2024-03-23T08:20:42Z",
      "end_time": "2024-03-23T08:49:11Z",
      "error_code": "",
      "error_msg": "",
      "job_id": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6",
      "job_type": "UPGRADE",
      "project_id": "7b7705dce1e847b08b3b16dda67fec24",
      "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
      "status": "COMPLETE",
      "sub_jobs": [
        {
          "begin_time": "2024-03-23T08:47:11Z",
          "end_time": "2024-03-23T08:47:11Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "481a5ab3-b3ff-46fa-b074-d3b8e09ab9cb",
          "job_type": "UPGRADE_TRAFFIC_SWITCH",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        },
        {
          "begin_time": "2024-03-23T08:20:42Z",
          "end_time": "2024-03-23T08:46:44Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "c4cf4e5b-fa53-427d-ad43-497e7a876c2e",
          "job_type": "UPGRADE_INIT",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        },
        {
          "begin_time": "2024-03-23T08:49:11Z",
          "end_time": "2024-03-23T08:49:11Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "ee56e027-5d52-4bd9-abba-9821a742a466",
          "job_type": "UPGRADE_COMPLETE",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6"
  },
  "request_id": "029f8cca-4d92-4b3e-9370-b36d382f969b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
