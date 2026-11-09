# ListAllTestCases

查询用例列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/{{project_id}}/testcases/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --associate_issue_detail
    optional    boolean    body    是否返回需求具体信息（返回需求名称，需求id）
  --associated_defects
    optional    boolean    body    是否关联缺陷（null：不限，false：未关联，true：已关联）
  --associated_issue
    optional    boolean    body    是否关联需求（null：不限，false：未关联，true：已关联）
  --case_type
    optional    integer    body    用例类型
  --case_uris.[N]
    optional    array<string>    body    用例URI集合
  --create_end_time
    optional    string    body    创建结束时间
  --create_start_time
    optional    string    body    创建开始时间
  --creator_ids.[N]
    optional    array<string>    body    创建者ID集合
  --custom_field_info.[N].field_name
    optional    string    body    自定义字段名，优先取id再取fieldName
  --custom_field_info.[N].id
    optional    integer    body    测试用例自定义字段Id
  --custom_field_info.[N].values.[N]
    optional    array<string>    body    测试用例自定义字段值
  --execute_end_time
    optional    string    body    执行结束时间
  --execute_start_time
    optional    string    body    执行开始时间
  --executor_ids.[N]
    optional    array<string>    body    执行者ID集合
  --exeplatforms.[N]
    optional    array<string>    body    执行平台
  --feature_uri
    optional    string    body    目录URI
  --include_sub_feature
    optional    boolean    body    是否查询子目录的用例，默认true
  --include_sub_issue
    optional    boolean    body    是否查询子需求关联的用例，默认true
  --is_keyword
    optional    boolean    body    是否组合关键字
  --issue_id
    optional    string    body    需求编号
  --issue_tree_search
    optional    boolean    body    是否是需求树点击的查询关联用例
  --iteration_ids.[N]
    optional    array<string>    body    归属迭代ID集合
  --keyword
    optional    string    body    关键字查询，用例名或编号
  --label_ids.[N]
    optional    array<string>    body    标签ID集合
  --module_ids.[N]
    optional    array<string>    body    模块ID集合
  --not_assign_task
    optional    boolean    body    该字段为false,则查询全量用例，为true表示查询未分配测试套的用例
  --own
    optional    boolean    body    是否是我的
  --owner_ids.[N]
    optional    array<string>    body    处理者ID集合
  --page_no
    optional    integer    body    当前页数
  --page_size
    optional    integer    body    每页条数
  --rank_ids.[N]
    optional    array<string>    body    用例等级ID集合
  --result_codes.[N]
    optional    array<string>    body    结果Code集合
  --review_status
    optional    integer    body    用例评审状态
  --service_type
    optional    integer    body    服务类型
  --service_types.[N]
    optional    array<integer>    body    服务类型集合
  --sort_field
    optional    string    body    排序字段
  --sort_type
    optional    string    body    排序方式
  --stage_type
    optional    integer    body    阶段过程（2：测试设计，3：测试执行，4：质量报告）
  --status_codes.[N]
    optional    array<string>    body    状态Code集合
  --task_uri
    optional    string    body    测试套uri
  --test_designs.[N]
    optional    array<boolean>    body    是否来自测试设计（null或者[true, false]：不限，[true]：来自测试设计，[false]：否来自测试设计）
  --test_types.[N]
    optional    array<string>    body    类型
  --useOffset
    optional    boolean    body    -
  --version_uri
    optional    string    body    版本URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListAllTestCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListAllTestCases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associate_issue_detail": true,
    "associated_defects": true,
    "associated_issue": true,
    "case_type": 0,
    "case_uris": [
      {}
    ],
    "create_end_time": "2021-11-04 23:59:59",
    "create_start_time": "2021-11-04 00:00:00",
    "creator_ids": [
      {}
    ],
    "custom_field_info": [
      {
        "field_name": "custom_field_10",
        "id": 1,
        "values": [
          {}
        ]
      }
    ],
    "execute_end_time": "2021-11-04 23:59:59",
    "execute_start_time": "2021-11-04 00:00:00",
    "executor_ids": [
      {}
    ],
    "exeplatforms": [
      {}
    ],
    "feature_uri": "004s6kfel2q",
    "include_sub_feature": false,
    "include_sub_issue": false,
    "is_keyword": false,
    "issue_id": "3917852",
    "issue_tree_search": false,
    "iteration_ids": [
      {}
    ],
    "keyword": "用例名",
    "label_ids": [
      {}
    ],
    "module_ids": [
      {}
    ],
    "not_assign_task": true,
    "own": true,
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "rank_ids": [
      {}
    ],
    "result_codes": [
      {}
    ],
    "review_status": 0,
    "service_type": 3,
    "service_types": [
      {}
    ],
    "sort_field": "testCaseNumber",
    "sort_type": "ASC",
    "stage_type": 2,
    "status_codes": [
      {}
    ],
    "task_uri": "taskUri",
    "test_designs": [
      {}
    ],
    "test_types": [
      {}
    ],
    "useOffset": true,
    "version_uri": "005t8asecn21"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListAllTestCases --cli-profile=profileName --cli-jsonInput=request.json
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
    string    用例URI
  result.value.[N].name
    string    用例名称
  result.value.[N].owner.id
    string    ID
  result.value.[N].owner.name
    string    名称
  result.value.[N].status.id
    string    ID
  result.value.[N].status.name
    string    名称
  result.value.[N].result.id
    string    ID
  result.value.[N].result.name
    string    名称
  result.value.[N].module.id
    string    ID
  result.value.[N].module.name
    string    名称
  result.value.[N].iteration.id
    string    ID
  result.value.[N].iteration.name
    string    名称
  result.value.[N].exeplatform
    string    执行平台，如：apittest,其他三方执行平台
  result.value.[N].number
    string    用例编号
  result.value.[N].description
    string    用例描述
  result.value.[N].rank_id
    string    用例等级
  result.value.[N].feature_uri
    string    目录URI
  result.value.[N].release_dev
    string    版本号
  result.value.[N].is_keyword
    boolean    是否组合关键字
  result.value.[N].script_url
    string    脚本路径
  result.value.[N].report_url
    string    实时报告地址
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].service_type.id
    string    ID
  result.value.[N].service_type.name
    string    名称
  result.value.[N].test_type.id
    integer    数据库存储数字
  result.value.[N].test_type.name
    string    页面显示值
  result.value.[N].create_info.time
    string    创建时间
  result.value.[N].create_info.timestamp
    integer    创建时间时间戳
  result.value.[N].create_info.user_id
    string    用户ID
  result.value.[N].create_info.user_name
    string    用户名称
  result.value.[N].execute_info.time
    string    执行开始时间
  result.value.[N].execute_info.timestamp
    integer    执行开始时间时间戳
  result.value.[N].execute_info.duration
    string    执行时长
  result.value.[N].execute_info.user_id
    string    用户ID
  result.value.[N].execute_info.user_name
    string    用户名称
  result.value.[N].execute_info.execute_times
    integer    执行次数
  result.value.[N].associate_issue_info.associate
    boolean    是否已关联
  result.value.[N].associate_issue_info.issue_id
    string    需求ID
  result.value.[N].associate_issue_info.tracker_id
    string    需求类型
  result.value.[N].associate_issue_info.board_id
    string    工作项层级ID
  result.value.[N].associate_issue_info.tracker_name
    string    需求类型名称
  result.value.[N].associate_defect_info.associate
    boolean    是否已关联
  result.value.[N].associate_defect_info.associate_count
    integer    关联缺陷数
  result.value.[N].case_type
    integer    用例类型
  result.value.[N].labels.[N].uri
    string    uri主键
  result.value.[N].labels.[N].region
    string    逻辑region
  result.value.[N].labels.[N].label_name
    string    标签名称
  result.value.[N].labels.[N].service_type
    string    服务类型
  result.value.[N].labels.[N].resource_type
    string    所属资源类型（TestCase：用例，Task：测试套）
  result.value.[N].labels.[N].project_id
    string    项目ID
  result.value.[N].custom_field_info.[N].type
    string    字段类型（单行文本text、多行文本textArea、单选框radio、多选框checkBox、日期date、数字number、单选用户user）
  result.value.[N].custom_field_info.[N].value
    string    测试用例自定义字段值
  result.value.[N].custom_field_info.[N].custom_field_param
    string    项目用例自定义字段入参或者返回参数名称
  result.value.[N].custom_field_info.[N].user_name
    string    user类型测试用例自定义字段对应用户名，其它类型字段不返回
  result.value.[N].is_test_design
    boolean    是否来自测试设计（null：不限，false：否来自测试设计，true：来自测试设计）
  result.value.[N].last_modified
    integer    最后修改时间（null：不限）
  result.value.[N].review_status
    integer    用例评审状态（null：0至127）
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
        "associate_defect_info": {
          "associate": true,
          "associate_count": 1
        },
        "associate_issue_info": {
          "associate": true,
          "board_id": "443ef10e6c954b00a24ed6ce6864854a",
          "issue_id": "4654022505049243648",
          "tracker_id": "1",
          "tracker_name": "IR"
        },
        "case_type": 0,
        "create_info": {
          "time": "2021-11-06 00:00:01",
          "timestamp": 1660617231016,
          "user_id": "efdb403066474ab08836b9eeaaa23bca",
          "user_name": "测试Tester"
        },
        "custom_field_info": [
          {
            "custom_field_param": "custom_field_1",
            "type": "text",
            "user_name": "TesterA",
            "value": "aaa111"
          }
        ],
        "description": "用例描述",
        "execute_info": {
          "duration": "00:00:10",
          "execute_times": 1,
          "time": "2021-11-06 12:00:00",
          "timestamp": 1660617231016,
          "user_id": "efdb403066474ab08836b9eeaaa23bca",
          "user_name": "测试Tester"
        },
        "exeplatform": "apittest",
        "feature_uri": "001rv8u6cts1",
        "is_keyword": false,
        "is_test_design": true,
        "iteration": {
          "id": "id",
          "name": "name"
        },
        "labels": [
          {
            "uri": "004sobn0n0t2"
          },
          {
            "uri": "004sobn0n0t3"
          }
        ],
        "last_modified": 1705580778,
        "module": {
          "id": "id",
          "name": "name"
        },
        "name": "测试用例",
        "number": "10010",
        "owner": {
          "id": "id",
          "name": "name"
        },
        "project_uuid": "bcfb102f3bef45ab87f0f9ea6fc4f49c",
        "rank_id": "2",
        "release_dev": "1.0.1",
        "report_url": "string",
        "result": {
          "id": "id",
          "name": "name"
        },
        "review_status": 1,
        "script_url": "/script/test.py",
        "service_type": {
          "id": "id",
          "name": "name"
        },
        "status": {
          "id": "id",
          "name": "name"
        },
        "test_type": {
          "id": 1,
          "name": "显示值"
        },
        "uri": "001rv8lk4he"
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
