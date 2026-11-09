# ListTestCasesByIssue

查询需求下的用例列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /testrelation/v4/{{project_id}}/issues/{{issue_id}}/testcases/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    需求id
  --key_word
    optional    string    body    关键字
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页数量
  --rank_ids.[N]
    optional    array<string>    body    用例等级ID集合
  --relate_type
    optional    string    body    关联关系类型
  --result_codes.[N]
    optional    array<string>    body    结果Code集合
  --sort_field
    optional    string    body    排序字段
  --sort_type
    optional    string    body    排序类型
  --version_uri
    optional    string    body    版本uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestCasesByIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestCasesByIssue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "key_word": "keyWord",
    "page_no": 1,
    "page_size": 10,
    "rank_ids": [
      {}
    ],
    "relate_type": "bug/requirement",
    "result_codes": [
      {}
    ],
    "sort_field": "name",
    "sort_type": "DESC",
    "version_uri": "858ds8ew2"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestCasesByIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.case_status_map.{*}
    integer    用例状态
  result.value.new_create
    integer    新建态
  result.value.designing
    integer    设计态
  result.value.finished
    integer    完成态
  result.value.testing
    integer    测试态
  result.value.test_case_num
    integer    需求关联的用例数量
  result.value.testcases.[N].uri
    string    资源URI
  result.value.testcases.[N].type
    string    资源类型
  result.value.testcases.[N].author
    string    创建人
  result.value.testcases.[N].name
    string    名称
  result.value.testcases.[N].rank
    integer    级别
  result.value.testcases.[N].preparation
    string    前置条件
  result.value.testcases.[N].remark
    string    备注
  result.value.testcases.[N].stage
    string    测试阶段
  result.value.testcases.[N].activity
    string    测试类型
  result.value.testcases.[N].keywords
    string    关键词
  result.value.testcases.[N].market
    string    apitest标记是否代码已提交
  result.value.testcases.[N].designer
    string    设计者
  result.value.testcases.[N].tags
    string    标签
  result.value.testcases.[N].execute_parameter
    string    执行参数
  result.value.testcases.[N].region
    string    逻辑region
  result.value.testcases.[N].owner
    string    处理人id，IteratorTestCase字段
  result.value.testcases.[N].last_modifier
    string    最后修改人
  result.value.testcases.[N].last_modified
    string    最后修改时间
  result.value.testcases.[N].last_modified_timestamp
    integer    修改时间时间戳
  result.value.testcases.[N].last_change_time
    string    最后变更时间
  result.value.testcases.[N].version_uri
    string    版本URI
  result.value.testcases.[N].origin_uri
    string    源资源URI
  result.value.testcases.[N].parent_uri
    string    父资源URI
  result.value.testcases.[N].parent_path
    string    父资源路径
  result.value.testcases.[N].creation_version_uri
    string    创建版本URI
  result.value.testcases.[N].creation_date
    string    创建时间
  result.value.testcases.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.testcases.[N].author_name
    string    创建人名称
  result.value.testcases.[N].comment
    string    备注
  result.value.testcases.[N].number
    string    编号
  result.value.testcases.[N].case_type
    integer    用例类型
  result.value.testcases.[N].platform_type
    integer    执行平台类型
  result.value.testcases.[N].service_type
    integer    服务类型
  result.value.testcases.[N].service_type_name
    string    服务类型名称
  result.value.testcases.[N].test_type
    integer    测试类型
  result.value.testcases.[N].test_type_name
    string    测试类型名称
  result.value.testcases.[N].design_note
    string    设计描述
  result.value.testcases.[N].test_step
    string    测试步骤
  result.value.testcases.[N].expect_output
    string    期望结果
  result.value.testcases.[N].env_type
    string    测试环境类型
  result.value.testcases.[N].exe_platform
    string    执行平台
  result.value.testcases.[N].testcase_project
    string    测试工程
  result.value.testcases.[N].svn_script_path
    string    脚本路径
  result.value.testcases.[N].map_restrict
    string    约束条件
  result.value.testcases.[N].network_script_name
    string    网络脚本名
  result.value.testcases.[N].auto_type
    integer    自动化类型，非自动化:0, 是自动化:1
  result.value.testcases.[N].to_be_auto_exec
    integer    被自动化执行
  result.value.testcases.[N].last_result
    string    最后一次结果
  result.value.testcases.[N].last_result_uri
    string    最后一次结果Uri
  result.value.testcases.[N].feature_uri
    string    目录Uri
  result.value.testcases.[N].feature_name
    string    目录名称
  result.value.testcases.[N].interface_name
    string    测试接口名
  result.value.testcases.[N].snp_no
    string    网络问题ID
  result.value.testcases.[N].dr_relation_id
    string    关联需求编号
  result.value.testcases.[N].issue_name
    string    需求名称
  result.value.testcases.[N].test_base_num
    string    测试基数
  result.value.testcases.[N].automatically_executed
    integer    是否被自动化执行
  result.value.testcases.[N].first_execute_time
    string    第一次执行时间
  result.value.testcases.[N].detect_type
    string    检测类型
  result.value.testcases.[N].execute_param
    string    执行参数
  result.value.testcases.[N].test_feature
    string    分析领域
  result.value.testcases.[N].is_contract_testcase
    integer    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  result.value.testcases.[N].time_cost
    number    总共耗时
  result.value.testcases.[N].be_auto_type_time
    string    记录用例由非自动化变为自动化类型的时间
  result.value.testcases.[N].compare_number
    string    配对用例编号
  result.value.testcases.[N].scene_flag
    string    场景标识
  result.value.testcases.[N].base_flag
    string    场景标识
  result.value.testcases.[N].para_validator
    string    区别是否从yaml中生成的用例，默认false
  result.value.testcases.[N].knet_node_id
    string    knet节点id
  result.value.testcases.[N].last_exe_author
    string    最后一次执行用户
  result.value.testcases.[N].cloud_carrier
    string    运营商
  result.value.testcases.[N].market_place
    string    应用市场
  result.value.testcases.[N].test_mind_id
    string    脑图id
  result.value.testcases.[N].test_mind_url
    string    脑图url
  result.value.testcases.[N].commit_url
    string    git提交url
  result.value.testcases.[N].test_pattern_number
    string    测试模式编号
  result.value.testcases.[N].test_factor_number
    string    测试因子编号
  result.value.testcases.[N].status_code
    string    状态Code
  result.value.testcases.[N].result_code
    string    结果Code
  result.value.testcases.[N].release_id
    string    迭代ID
  result.value.testcases.[N].label_id
    string    标签ID
  result.value.testcases.[N].labels.[N].uri
    string    uri主键
  result.value.testcases.[N].labels.[N].region
    string    逻辑region
  result.value.testcases.[N].labels.[N].label_name
    string    标签名称
  result.value.testcases.[N].labels.[N].service_type
    string    服务类型
  result.value.testcases.[N].labels.[N].resource_type
    string    所属资源类型（TestCase：用例，Task：测试套）
  result.value.testcases.[N].labels.[N].project_id
    string    项目ID
  result.value.testcases.[N].module_id
    string    模块ID
  result.value.testcases.[N].module_name
    string    模块名称
  result.value.testcases.[N].module_path
    string    模块path
  result.value.testcases.[N].module_path_name
    string    模块路径名称
  result.value.testcases.[N].execute_latest_time
    string    最后执行时间
  result.value.testcases.[N].execute_duration
    string    执行时长
  result.value.testcases.[N].execute_times
    integer    执行次数
  result.value.testcases.[N].is_keyword
    integer    是否关键用例
  result.value.testcases.[N].release_dev
    string    测试版本号
  result.value.testcases.[N].new_created
    string    是否用户新增用例
  result.value.testcases.[N].project_uuid
    string    项目ID
  result.value.testcases.[N].creation_version_name
    string    创建版本名称，原逻辑marshall添加字段
  result.value.testcases.[N].feature_path
    string    特性路径，原逻辑marshall添加字段
  result.value.testcases.[N].testcase_uri
    string    实体用例Uri，IteratorTestCase字段
  result.value.testcases.[N].owner_name
    string    处理人名称
  result.value.testcases.[N].iterator_case_uri
    string    迭代用例Uri，IteratorTestCase字段
  result.value.testcases.[N].script_link
    string    脚本链接scriptLink
  result.value.testcases.[N].custom_field_1
    string    自定义字段1
  result.value.testcases.[N].custom_field_2
    string    自定义字段2
  result.value.testcases.[N].custom_field_3
    string    自定义字段3
  result.value.testcases.[N].custom_field_4
    string    自定义字段4
  result.value.testcases.[N].custom_field_5
    string    自定义字段5
  result.value.testcases.[N].custom_field_6
    string    自定义字段6
  result.value.testcases.[N].custom_field_7
    string    自定义字段7
  result.value.testcases.[N].custom_field_8
    string    自定义字段8
  result.value.testcases.[N].custom_field_9
    string    自定义字段9
  result.value.testcases.[N].custom_field_10
    string    自定义字段10
  result.value.testcases.[N].custom_field_11
    string    自定义字段11
  result.value.testcases.[N].custom_field_12
    string    自定义字段12
  result.value.testcases.[N].custom_field_13
    string    自定义字段13
  result.value.testcases.[N].custom_field_14
    string    自定义字段14
  result.value.testcases.[N].custom_field_15
    string    自定义字段15
  result.value.testcases.[N].custom_field_16
    string    自定义字段16
  result.value.testcases.[N].custom_field_17
    string    自定义字段17
  result.value.testcases.[N].custom_field_18
    string    自定义字段18
  result.value.testcases.[N].custom_field_19
    string    自定义字段19
  result.value.testcases.[N].custom_field_20
    string    自定义字段20
  result.value.testcases.[N].custom_field_21
    string    自定义字段21
  result.value.testcases.[N].custom_field_22
    string    自定义字段22
  result.value.testcases.[N].custom_field_23
    string    自定义字段23
  result.value.testcases.[N].custom_field_24
    string    自定义字段24
  result.value.testcases.[N].custom_field_25
    string    自定义字段25
  result.value.total_count
    integer    用例总数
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
      "case_status_map": {
        "{*}": 0
      },
      "designing": 1,
      "finished": 1,
      "new_create": 1,
      "test_case_num": 1,
      "testcases": [
        ""
      ],
      "testing": 1,
      "total_count": 1
    }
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
