# ShowTask

查询测试套件详情

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v4/{{project_uuid}}/tasks/{{task_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    path    项目id
  --task_uri
    required    string    path    测试套件uri
  --version_uri
    optional    string    query    分支/迭代uri
```

## 请求示例

```bash
hcloud Cloudtest ShowTask --cli-profile=profileName --project_uuid=value --task_uri=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    测试任务URI
  result.value.name
    string    测试任务名称
  result.value.stage
    string    测试阶段
  result.value.number
    string    编号
  result.value.tags
    string    标签
  result.value.description
    string    描述
  result.value.region
    string    区域
  result.value.author_id
    string    创建人ID
  result.value.author_name
    string    创建人名称
  result.value.owner_id
    string    责任人ID
  result.value.owner_name
    string    责任人名称
  result.value.parent_uri
    string    父任务URI
  result.value.parent_path
    string    父任务路径
  result.value.origin_uri
    string    源任务URI
  result.value.version_uri
    string    版本URI
  result.value.branch_uri
    string    分支URI
  result.value.version_name
    string    版本名称
  result.value.creation_date
    string    创建时间
  result.value.create_date_timestamp
    integer    创建时间时间戳
  result.value.update_time
    string    更新时间
  result.value.update_time_timestamp
    integer    更新时间时间戳
  result.value.relation_change_time
    string    关联关系修改时时间
  result.value.relation_change_time_timestamp
    integer    关联关系修改时间时间戳
  result.value.test_case_condition
    string    动态任务用例过滤条件
  result.value.updator_id
    string    修改人Id
  result.value.updator_name
    string    修改人名称
  result.value.relation_changer_id
    string    关联关系修改人Id
  result.value.service_type
    integer    服务类型ID
  result.value.service_type_name
    string    服务类型名称
  result.value.tag_list.[N]
    array<string>    标签名称集合
  result.value.module_id
    string    模块ID
  result.value.module_name
    string    模块名称
  result.value.module_path
    string    模块path
  result.value.module_path_name
    string    模块路径名称
  result.value.release_dev
    string    发布版本号
  result.value.ext_param
    string    扩展参数
  result.value.execute_way
    integer    执行方式（1：串行，2：并行）
  result.value.execute_type
    integer    执行类型（0：冒烟，1：定时）
  result.value.status_code
    integer    生命周期状态Code
  result.value.status_name
    string    生命周期状态名称
  result.value.result_code
    integer    执行结果Code
  result.value.result_name
    string    执行状态名称
  result.value.execute_status_code
    integer    Echo执行状态Code
  result.value.execute_status_name
    string    Echo执行状态名称
  result.value.executor_id
    string    执行人ID
  result.value.executor_name
    string    执行人名称
  result.value.execute_latest_time
    string    最近执行时间
  result.value.execute_latest_time_timestamp
    integer    最近执行时间时间戳
  result.value.execute_duration
    string    执行时长
  result.value.execute_times
    integer    执行次数
  result.value.project_uuid
    string    项目ID
  result.value.case_operation_info.test_cases_info.[N].sort
    integer    排序顺序
  result.value.case_operation_info.test_cases_info.[N].case_uri
    string    用例uri
  result.value.case_operation_info.test_cases_info.[N].is_available
    integer    是否可用
  result.value.case_operation_info.test_cases_info.[N].test_case_name
    string    用例名称
  result.value.case_operation_info.test_cases_info.[N].test_case_number
    string    用例编号
  result.value.case_operation_info.set_up_cases_info.[N].sort
    integer    排序顺序
  result.value.case_operation_info.set_up_cases_info.[N].case_uri
    string    用例uri
  result.value.case_operation_info.set_up_cases_info.[N].is_available
    integer    是否可用
  result.value.case_operation_info.set_up_cases_info.[N].test_case_name
    string    用例名称
  result.value.case_operation_info.set_up_cases_info.[N].test_case_number
    string    用例编号
  result.value.case_operation_info.tear_down_cases_info.[N].sort
    integer    排序顺序
  result.value.case_operation_info.tear_down_cases_info.[N].case_uri
    string    用例uri
  result.value.case_operation_info.tear_down_cases_info.[N].is_available
    integer    是否可用
  result.value.case_operation_info.tear_down_cases_info.[N].test_case_name
    string    用例名称
  result.value.case_operation_info.tear_down_cases_info.[N].test_case_number
    string    用例编号
  result.value.assign_case_num
    integer    关联用例数
  result.value.finish_case_num
    integer    已完成用例数量
  result.value.assign_defect_num
    integer    关联缺陷数量
  result.value.task_assign_msg
    string    任务关联用例变更提示信息
  result.value.iterator_version_uri
    string    测试套所属迭代uri，非迭代下创建的测试套返回null
  result.value.result_number_list.[N].name
    string    名称
  result.value.result_number_list.[N].value
    integer    值
  result.value.result_number_list.[N].code
    string    编码
  result.value.finish_date
    string    测试套完成时间
  result.value.finish_date_timestamp
    integer    测试套完成时间戳
  result.value.plan_start_date
    string    计划开始时间
  result.value.plan_start_timestamp
    integer    计划开始时间戳
  result.value.plan_end_date
    string    计划结束时间
  result.value.plan_end_timestamp
    integer    计划结束时间戳
  result.value.expiration_status
    integer    测试套超期状态值，分别为：无状态(null)、未超期(0)、即将超期(1)、已超期(2)、延期完成(3)、按期完成(4)
  result.value.expiration_status_name
    string    测试套超期状态名称，分别为：无状态(不显示状态)、未超期(Unexpired)、即将超期(About to expire)、已超期(Expired)、延期完成(Delayed completion)、按期完成(On schedule completion)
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
    "value": {
      "assign_case_num": 2,
      "assign_defect_num": 2,
      "author_id": "b088303066476b9eaefdb44aa23bca",
      "author_name": "创建人名称",
      "branch_uri": "b9eaw1es2fdb12",
      "case_operation_info": {
        "set_up_cases_info": [
          {
            "case_uri": "89kjdkfikddkuvy",
            "is_available": 1,
            "sort": 1,
            "test_case_name": "名称01",
            "test_case_number": "编号01"
          }
        ],
        "tear_down_cases_info": [
          {
            "case_uri": "89kjdkfikddkuvy",
            "is_available": 1,
            "sort": 1,
            "test_case_name": "名称01",
            "test_case_number": "编号01"
          }
        ],
        "test_cases_info": [
          {
            "case_uri": "89kjdkfikddkuvy",
            "is_available": 1,
            "sort": 1,
            "test_case_name": "名称01",
            "test_case_number": "编号01"
          }
        ]
      },
      "create_date_timestamp": 1660617231016,
      "creation_date": "string",
      "description": "描述",
      "execute_duration": "00:00:42",
      "execute_latest_time": "string",
      "execute_latest_time_timestamp": 1660617231016,
      "execute_status_code": 1,
      "execute_status_name": "运行中",
      "execute_times": 1,
      "execute_type": 1,
      "execute_way": 1,
      "executor_id": "11hj3qaw4jnkdsfts",
      "executor_name": "执行人名称",
      "expiration_status": 0,
      "expiration_status_name": "未超期",
      "ext_param": "扩展参数",
      "finish_case_num": 2,
      "finish_date": "string",
      "finish_date_timestamp": 1660617231016,
      "iterator_version_uri": "001ta94t35a",
      "module_id": "hyuiugifdso",
      "module_name": "模块名称01",
      "module_path": "id1/id2",
      "module_path_name": "模块1/模块2",
      "name": "名称01",
      "number": "编号01",
      "origin_uri": "d1j2f30cvpkq",
      "owner_id": "efdb403066474ab08836b9eaa23bca",
      "owner_name": "责任人名称",
      "parent_path": "/d2017a1b4fbd4a8e995611c2d6e0c301/01hs9bgkr98/",
      "parent_uri": "00rt40cvpkq",
      "plan_end_date": "string",
      "plan_end_timestamp": 1660617261016,
      "plan_start_date": "string",
      "plan_start_timestamp": 1660617231016,
      "project_uuid": "klasier2dfj3qaw4jedfts",
      "region": "cn-north-7",
      "relation_change_time": "string",
      "relation_change_time_timestamp": 1660617231016,
      "relation_changer_id": "b088303066476b9eaefdb44aa23bca",
      "release_dev": "版本号01",
      "result_code": 1,
      "result_name": "1",
      "result_number_list": [
        {
          "name": "新建",
          "value": 22
        }
      ],
      "service_type": 0,
      "service_type_name": "功能测试",
      "stage": "alpha",
      "status_code": 1,
      "status_name": "1",
      "tag_list": [
        "标签1"
      ],
      "tags": "e79798f0f4424f16b189558bad1206aa,6e3c9767092948f0bd15d4f1b479ee0c",
      "task_assign_msg": "任务创建成功，%s条用例成功添加，%s条用例不存在无法添加。",
      "test_case_condition": "[{\"fieldName\":\"autoType\",\"fieldValue\":\"0\",\"operator\":\"=\"}]",
      "update_time": "string",
      "update_time_timestamp": 1660617231016,
      "updator_id": "b088303066476b9eaefdb44aa23bca",
      "updator_name": "名称01",
      "uri": "001s16gt6q5",
      "version_name": "分支",
      "version_uri": "b9eaw1es2fdb12"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
