# ListOwnTestCases

获取责任人是自己的测试用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/current-user/testcases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --page_no
    required    integer    query    当前页数
  --page_size
    required    integer    query    每页条数
  --keyword
    optional    string    query    关键字查询，用例名或编号
  --sort_field
    optional    string    query    排序字段
  --sort_type
    optional    string    query    排序方式
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListOwnTestCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListOwnTestCases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "keyword": "value",
    "page_no": 1,
    "page_size": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListOwnTestCases --cli-profile=profileName --cli-jsonInput=request.json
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
  result.value.[N].preparation
    string    前置条件
  result.value.[N].remark
    string    备注
  result.value.[N].stage
    string    测试阶段
  result.value.[N].activity
    string    测试类型
  result.value.[N].keywords
    string    关键词
  result.value.[N].market
    string    apitest标记是否代码已提交
  result.value.[N].designer
    string    设计者
  result.value.[N].tags
    string    标签
  result.value.[N].execute_parameter
    string    执行参数
  result.value.[N].region
    string    逻辑region
  result.value.[N].owner
    string    处理人id，IteratorTestCase字段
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
  result.value.[N].case_type
    integer    用例类型
  result.value.[N].platform_type
    integer    执行平台类型
  result.value.[N].service_type
    integer    服务类型
  result.value.[N].service_type_name
    string    服务类型名称
  result.value.[N].test_type
    integer    测试类型
  result.value.[N].test_type_name
    string    测试类型名称
  result.value.[N].design_note
    string    设计描述
  result.value.[N].test_step
    string    测试步骤
  result.value.[N].expect_output
    string    期望结果
  result.value.[N].env_type
    string    测试环境类型
  result.value.[N].exe_platform
    string    执行平台
  result.value.[N].testcase_project
    string    测试工程
  result.value.[N].svn_script_path
    string    脚本路径
  result.value.[N].map_restrict
    string    约束条件
  result.value.[N].network_script_name
    string    网络脚本名
  result.value.[N].auto_type
    integer    自动化类型，非自动化:0, 是自动化:1
  result.value.[N].to_be_auto_exec
    integer    被自动化执行
  result.value.[N].last_result
    string    最后一次结果
  result.value.[N].last_result_uri
    string    最后一次结果Uri
  result.value.[N].feature_uri
    string    目录Uri
  result.value.[N].feature_name
    string    目录名称
  result.value.[N].interface_name
    string    测试接口名
  result.value.[N].snp_no
    string    网络问题ID
  result.value.[N].dr_relation_id
    string    关联需求编号
  result.value.[N].issue_name
    string    需求名称
  result.value.[N].test_base_num
    string    测试基数
  result.value.[N].automatically_executed
    integer    是否被自动化执行
  result.value.[N].first_execute_time
    string    第一次执行时间
  result.value.[N].detect_type
    string    检测类型
  result.value.[N].execute_param
    string    执行参数
  result.value.[N].test_feature
    string    分析领域
  result.value.[N].is_contract_testcase
    integer    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  result.value.[N].time_cost
    number    总共耗时
  result.value.[N].be_auto_type_time
    string    记录用例由非自动化变为自动化类型的时间
  result.value.[N].compare_number
    string    配对用例编号
  result.value.[N].scene_flag
    string    场景标识
  result.value.[N].base_flag
    string    场景标识
  result.value.[N].para_validator
    string    区别是否从yaml中生成的用例，默认false
  result.value.[N].knet_node_id
    string    knet节点id
  result.value.[N].last_exe_author
    string    最后一次执行用户
  result.value.[N].cloud_carrier
    string    运营商
  result.value.[N].market_place
    string    应用市场
  result.value.[N].test_mind_id
    string    脑图id
  result.value.[N].test_mind_url
    string    脑图url
  result.value.[N].commit_url
    string    git提交url
  result.value.[N].test_pattern_number
    string    测试模式编号
  result.value.[N].test_factor_number
    string    测试因子编号
  result.value.[N].status_code
    string    状态Code
  result.value.[N].result_code
    string    结果Code
  result.value.[N].release_id
    string    迭代ID
  result.value.[N].label_id
    string    标签ID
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
  result.value.[N].module_id
    string    模块ID
  result.value.[N].module_name
    string    模块名称
  result.value.[N].module_path
    string    模块path
  result.value.[N].module_path_name
    string    模块路径名称
  result.value.[N].execute_latest_time
    string    最后执行时间
  result.value.[N].execute_duration
    string    执行时长
  result.value.[N].execute_times
    integer    执行次数
  result.value.[N].is_keyword
    integer    是否关键用例
  result.value.[N].release_dev
    string    测试版本号
  result.value.[N].new_created
    string    是否用户新增用例
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].creation_version_name
    string    创建版本名称，原逻辑marshall添加字段
  result.value.[N].feature_path
    string    特性路径，原逻辑marshall添加字段
  result.value.[N].testcase_uri
    string    实体用例Uri，IteratorTestCase字段
  result.value.[N].owner_name
    string    处理人名称
  result.value.[N].iterator_case_uri
    string    迭代用例Uri，IteratorTestCase字段
  result.value.[N].script_link
    string    脚本链接scriptLink
  result.value.[N].custom_field_1
    string    自定义字段1
  result.value.[N].custom_field_2
    string    自定义字段2
  result.value.[N].custom_field_3
    string    自定义字段3
  result.value.[N].custom_field_4
    string    自定义字段4
  result.value.[N].custom_field_5
    string    自定义字段5
  result.value.[N].custom_field_6
    string    自定义字段6
  result.value.[N].custom_field_7
    string    自定义字段7
  result.value.[N].custom_field_8
    string    自定义字段8
  result.value.[N].custom_field_9
    string    自定义字段9
  result.value.[N].custom_field_10
    string    自定义字段10
  result.value.[N].custom_field_11
    string    自定义字段11
  result.value.[N].custom_field_12
    string    自定义字段12
  result.value.[N].custom_field_13
    string    自定义字段13
  result.value.[N].custom_field_14
    string    自定义字段14
  result.value.[N].custom_field_15
    string    自定义字段15
  result.value.[N].custom_field_16
    string    自定义字段16
  result.value.[N].custom_field_17
    string    自定义字段17
  result.value.[N].custom_field_18
    string    自定义字段18
  result.value.[N].custom_field_19
    string    自定义字段19
  result.value.[N].custom_field_20
    string    自定义字段20
  result.value.[N].custom_field_21
    string    自定义字段21
  result.value.[N].custom_field_22
    string    自定义字段22
  result.value.[N].custom_field_23
    string    自定义字段23
  result.value.[N].custom_field_24
    string    自定义字段24
  result.value.[N].custom_field_25
    string    自定义字段25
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
        "activity": "1",
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "auto_type": 1,
        "automatically_executed": 1,
        "base_flag": "true",
        "be_auto_type_time": "string",
        "case_type": 0,
        "cloud_carrier": "市场",
        "comment": "备注",
        "commit_url": "string",
        "compare_number": "api",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_name": "111111",
        "creation_version_uri": "001s16gt68e",
        "custom_field_1": "自定义字段1",
        "custom_field_10": "自定义字段10",
        "custom_field_11": "自定义字段11",
        "custom_field_12": "自定义字段12",
        "custom_field_13": "自定义字段13",
        "custom_field_14": "自定义字段14",
        "custom_field_15": "自定义字段15",
        "custom_field_16": "自定义字段16",
        "custom_field_17": "自定义字段17",
        "custom_field_18": "自定义字段18",
        "custom_field_19": "自定义字段19",
        "custom_field_2": "自定义字段2",
        "custom_field_20": "自定义字段20",
        "custom_field_21": "自定义字段21",
        "custom_field_22": "自定义字段22",
        "custom_field_23": "自定义字段23",
        "custom_field_24": "自定义字段24",
        "custom_field_25": "自定义字段25",
        "custom_field_3": "自定义字段3",
        "custom_field_4": "自定义字段4",
        "custom_field_5": "自定义字段5",
        "custom_field_6": "自定义字段6",
        "custom_field_7": "自定义字段7",
        "custom_field_8": "自定义字段8",
        "custom_field_9": "自定义字段9",
        "design_note": "市场",
        "designer": "张三",
        "detect_type": "15",
        "dr_relation_id": "20830062657;20830062217;DTS999999AAAA9999",
        "env_type": "TestAPI_h8eXDPryNiOsEBGvSG32",
        "exe_platform": "apitest",
        "execute_duration": "00:00:09",
        "execute_latest_time": "string",
        "execute_param": "6",
        "execute_parameter": "{a:123,b:456,c:'edit'}",
        "execute_times": 46,
        "expect_output": "用例结果为pass",
        "feature_name": "AAAA",
        "feature_path": "/00qs9tk745m/00qs9tlpv6r/00ssqnpuji0/",
        "feature_uri": "004sobn0n0t1",
        "first_execute_time": "string",
        "interface_name": "DtsInfoByNoPOST",
        "is_contract_testcase": 1,
        "is_keyword": 1,
        "issue_name": "需求",
        "iterator_case_uri": "00qs9tlpv6r",
        "keywords": "用例",
        "knet_node_id": "id",
        "label_id": "46a5dbfd770f445da87b1a50ee37a86b",
        "labels": [
          {
            "uri": "004sobn0n0t2"
          },
          {
            "uri": "004sobn0n0t3"
          }
        ],
        "last_change_time": "string",
        "last_exe_author": "李四",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "last_result": "Unavailable",
        "last_result_uri": "001snptba6m1",
        "map_restrict": "api",
        "market": "1",
        "market_place": "marketplace",
        "module_id": "60ace553eaf7c955f8cf1615",
        "module_name": "模块名称",
        "module_path": "id1/id2",
        "module_path_name": "模块1/模块2",
        "name": "名称",
        "network_script_name": "scripts.runs.CheckTestHomePage.java",
        "new_created": "1",
        "number": "编号",
        "origin_uri": "001rv5i9u14",
        "owner": "张三",
        "owner_name": "张三",
        "para_validator": "true",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "platform_type": 0,
        "preparation": "拥有测试权限",
        "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
        "rank": 1,
        "region": "cn-north-7",
        "release_dev": "fd89a8d9dce64c54ade3d7fc9d6cd2dd",
        "release_id": "9374510",
        "remark": "3",
        "result_code": "4sfsd82e",
        "scene_flag": "Debugging Case",
        "script_link": "链接",
        "service_type": 0,
        "service_type_name": "手工测试",
        "snp_no": "DTS999999AAAA9999",
        "stage": "3",
        "status_code": "4sfsd82e",
        "svn_script_path": "ApiTest/Test(API)_Alpha/src/scripts/user/script.java",
        "tags": "aa,bb",
        "test_base_num": "12",
        "test_factor_number": "4sfsd82e",
        "test_feature": "市场",
        "test_mind_id": "402882e172c12ee60172c1b4642900c99",
        "test_mind_url": "string",
        "test_pattern_number": "402882e",
        "test_step": "1、点击自动化测试",
        "test_type": 1,
        "test_type_name": "功能性测试",
        "testcase_project": "1",
        "testcase_uri": "00ssqnpuji0",
        "time_cost": 5000,
        "to_be_auto_exec": 0,
        "type": "TestVersion",
        "uri": "001s16gt6q5",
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
