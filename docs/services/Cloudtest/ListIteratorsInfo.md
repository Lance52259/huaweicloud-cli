# ListIteratorsInfo

查询迭代计划列表，包含统计信息，对版本强校验

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/iterators/info/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    body    项目ID
  --branch_uri
    optional    string    body    分支URI
  --current_stage
    optional    string    body    迭代计划所处节点
  --filter.pi_sprints.[N].pi_id
    optional    string    body    pi的id，层级关系：pi -> 迭代 -> 需求
  --filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    迭代列表
  --filter.plan_end_date_end
    optional    string    body    计划结束时间过滤结束时间点
  --filter.plan_end_date_start
    optional    string    body    计划结束间过滤开始时间点
  --iterator_uri
    optional    string    body    迭代计划URI
  --name
    optional    string    body    迭代计划名称（支持模糊搜索）
  --own
    optional    boolean    body    是否是我的
  --owner_ids.[N]
    optional    array<string>    body    迭代计划责任人集合
  --page_no
    optional    integer    body    当前页数
  --page_size
    optional    integer    body    每页条数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListIteratorsInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListIteratorsInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch_uri": "001rv71i97c",
    "current_stage": "create",
    "filter": {
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ],
      "plan_end_date_end": "string",
      "plan_end_date_start": "string"
    },
    "iterator_uri": "001rvn0bmn81",
    "name": "测试计划1",
    "own": true,
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "project_uuid": "2d2efdc18027483fa9dc2e1a17e694d5"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListIteratorsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    资源URI
  result.value.[N].type
    string    资源类型
  result.value.[N].author
    string    创建人
  result.value.[N].name
    string    名称
  result.value.[N].rank
    integer    级别
  result.value.[N].version
    string    待测版本
  result.value.[N].owner
    string    处理者ID
  result.value.[N].creator
    string    创建人ID
  result.value.[N].iterations
    string    关联迭代
  result.value.[N].description
    string    描述
  result.value.[N].region
    string    区域
  result.value.[N].last_modifier
    string    最后修改人
  result.value.[N].last_modified
    string    最后修改时间
  result.value.[N].last_modified_timestamp
    integer    修改时间时间戳
  result.value.[N].last_change_time
    string    最后变更时间
  result.value.[N].version_uri
    string    版本URI
  result.value.[N].origin_uri
    string    源资源URI
  result.value.[N].parent_uri
    string    父资源URI
  result.value.[N].parent_path
    string    父资源路径
  result.value.[N].creation_version_uri
    string    创建版本URI
  result.value.[N].creation_date
    string    创建时间
  result.value.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.[N].author_name
    string    创建人名称
  result.value.[N].comment
    string    备注
  result.value.[N].number
    string    编号
  result.value.[N].is_master
    integer    是否为Master分支
  result.value.[N].is_iterator
    integer    是否为迭代
  result.value.[N].plan_start_date
    string    开始时间
  result.value.[N].plan_end_date
    string    结束时间
  result.value.[N].service_id
    string    微服务ID
  result.value.[N].service_name
    string    微服务名
  result.value.[N].pbi_id
    string    PBI ID
  result.value.[N].pbi_name
    string    PBI信息
  result.value.[N].plan_id
    string    计划ID
  result.value.[N].metric_pbi_ids
    string    度量PBI ID
  result.value.[N].metric_pbi_id_names
    string    度量PBI名称
  result.value.[N].last_syn_date
    string    最后同步时间
  result.value.[N].is_closed
    string    版本是否关闭
  result.value.[N].asyn_git
    string    是否同步git库
  result.value.[N].schema_no
    integer    schema编号
  result.value.[N].finish_date
    string    迭代实际完成时间
  result.value.[N].owner_name
    string    处理者名称
  result.value.[N].creator_name
    string    创建人名称
  result.value.[N].current_stage
    string    当前所处阶段
  result.value.[N].service_types
    string    服务类型
  result.value.[N].risk_rating
    integer    风险等级
  result.value.[N].risk_des
    string    风险描述
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].domain_id
    string    租户ID
  result.value.[N].pi_id
    string    pi的id
  result.value.[N].start_date
    string    计划开始时间
  result.value.[N].start_date_timestamp
    integer    计划开始时间时间戳
  result.value.[N].end_date
    string    计划结束时间
  result.value.[N].end_date_timestamp
    integer    计划结束时间时间戳
  result.value.[N].actual_start_date
    string    实际开始时间
  result.value.[N].actual_start_date_timestamp
    integer    实际开始时间时间戳
  result.value.[N].actual_end_date
    string    实际完成时间
  result.value.[N].actual_end_date_timestamp
    integer    实际开始时间时间戳
  result.value.[N].is_expired
    string    是否超期
  result.value.[N].expired_info
    string    计划过期信息,空代表不超期，否则给出具体超期信息
  result.value.[N].stages.[N]
    array<string>    迭代计划，默认包含design,execute,report
  result.value.[N].design.issue_num
    integer    需求总数
  result.value.[N].design.issue_cover_num
    integer    已覆盖需求数
  result.value.[N].design.case_num
    integer    用例数
  result.value.[N].execute.execute_case_num
    integer    已执行用例数
  result.value.[N].execute.defect_num
    integer    缺陷总数
  result.value.[N].execute.completed_defect_num
    integer    已完成缺陷数
  result.value.[N].execute.case_success_rate
    string    测试用例通过率
  result.value.[N].execute.case_execution_rate
    string    用例执行率
  result.value.[N].report.case_success_rate
    string    用例通过率
  result.value.[N].report.case_complete_rate
    string    用例完成率
  result.value.[N].branch_uri
    string    所属分支URI
  result.value.[N].branch_name
    string    所属分支名称
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "actual_end_date": "2021-01-01",
        "actual_end_date_timestamp": 1660617231016,
        "actual_start_date": "2021-01-01",
        "actual_start_date_timestamp": 1660617231016,
        "asyn_git": "0",
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "branch_name": "基线",
        "branch_uri": "005t6ntjble",
        "comment": "备注",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_uri": "001s16gt68e",
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "张三",
        "current_stage": "create",
        "description": "这是描述",
        "design": {
          "case_num": 100,
          "issue_cover_num": 100,
          "issue_num": 100
        },
        "domain_id": "077825a74480d4cc0f4ac01fd3fad800",
        "end_date": "2021-01-01",
        "end_date_timestamp": 1660617231016,
        "execute": {
          "case_execution_rate": "100.0%",
          "case_success_rate": "100.0%",
          "completed_defect_num": 100,
          "defect_num": 100,
          "execute_case_num": 100
        },
        "expired_info": "已超期99天",
        "finish_date": "string",
        "is_closed": "0",
        "is_expired": "0",
        "is_iterator": 0,
        "is_master": 0,
        "iterations": "[\"12574997\"]",
        "last_change_time": "string",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "last_syn_date": "string",
        "metric_pbi_id_names": "[{\"pbiName\":{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[{\"catagary\":\"402-00024751\",\"id\":\"23381614\"}]},\"pbiId\":\"23381614\"}]",
        "metric_pbi_ids": "7075714;",
        "name": "名称",
        "number": "编号",
        "origin_uri": "001rv5i9u14",
        "owner": "efdb403066474ab08836b9eeaaa23bca",
        "owner_name": "处理者名称",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "pbi_id": "23381614",
        "pbi_name": "{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[]}",
        "pi_id": "1",
        "plan_end_date": "string",
        "plan_id": "16086987a0274cf98acd255c3029d589",
        "plan_start_date": "string",
        "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
        "rank": 1,
        "region": "cn-north-7",
        "report": {
          "case_complete_rate": "100.0%",
          "case_success_rate": "100.0%"
        },
        "risk_des": "存在风险",
        "risk_rating": 0,
        "schema_no": 12,
        "service_id": "73ad9ecbf32f44928b51a5d2c96720b8",
        "service_name": "CloudTMSSTest",
        "service_types": "[\"0\",\"1\",\"6\"]",
        "stages": [
          "design",
          "execute",
          "report"
        ],
        "start_date": "2021-01-01",
        "start_date_timestamp": 1660617231016,
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version": "1.0.0",
        "version_uri": "001s16gt68e"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
