# CreateVersionTestCase

在分支或者测试计划下创建用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/versions/{{version_id}}/testcases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --version_id
    required    string    path    分支或者迭代uri
  --name
    required    string    body    名称
  --activity
    optional    string    body    测试类型
  --add_to_iterator
    optional    string    body    对外需求添加到迭代标识
  --attachments.[N].doc_id
    optional    string    body    文档id
  --attachments.[N].file_name
    optional    string    body    文件名
  --attachments.[N].file_path
    optional    string    body    文件路径
  --attachments.[N].file_size
    optional    string    body    文件大小
  --attachments.[N].file_type
    optional    string    body    文件类型
  --attachments.[N].override
    optional    boolean    body    附件是否要被覆盖
  --attachments.[N].override_id
    optional    string    body    重复用例ID
  --attachments.[N].related_type
    optional    string    body    相关类型
  --attachments.[N].storage_system
    optional    string    body    区分文件存储系统
  --attachments.[N].store_file_name
    optional    string    body    保存文件名
  --attachments.[N].system_type
    optional    string    body    系统区分
  --author
    optional    string    body    创建人
  --auto_type
    optional    integer    body    自动化类型，非自动化:0, 是自动化:1
  --automatically_executed
    optional    integer    body    是否被自动化执行
  --base_flag
    optional    string    body    场景标识
  --be_auto_type_time
    optional    string    body    记录用例由非自动化变为自动化类型的时间
  --case_type
    optional    integer    body    用例类型
  --cloud_carrier
    optional    string    body    运营商
  --commit_url
    optional    string    body    git提交url
  --compare_number
    optional    string    body    配对用例编号
  --creation_version_uri
    optional    string    body    创建版本Uri
  --custom_field_1
    optional    string    body    自定义字段1
  --custom_field_10
    optional    string    body    自定义字段10
  --custom_field_11
    optional    string    body    自定义字段11
  --custom_field_12
    optional    string    body    自定义字段12
  --custom_field_13
    optional    string    body    自定义字段13
  --custom_field_14
    optional    string    body    自定义字段14
  --custom_field_15
    optional    string    body    自定义字段15
  --custom_field_16
    optional    string    body    自定义字段16
  --custom_field_17
    optional    string    body    自定义字段17
  --custom_field_18
    optional    string    body    自定义字段18
  --custom_field_19
    optional    string    body    自定义字段19
  --custom_field_2
    optional    string    body    自定义字段2
  --custom_field_20
    optional    string    body    自定义字段20
  --custom_field_21
    optional    string    body    自定义字段21
  --custom_field_22
    optional    string    body    自定义字段22
  --custom_field_23
    optional    string    body    自定义字段23
  --custom_field_24
    optional    string    body    自定义字段24
  --custom_field_25
    optional    string    body    自定义字段25
  --custom_field_3
    optional    string    body    自定义字段3
  --custom_field_4
    optional    string    body    自定义字段4
  --custom_field_5
    optional    string    body    自定义字段5
  --custom_field_6
    optional    string    body    自定义字段6
  --custom_field_7
    optional    string    body    自定义字段7
  --custom_field_8
    optional    string    body    自定义字段8
  --custom_field_9
    optional    string    body    自定义字段9
  --design_note
    optional    string    body    设计描述
  --designer
    optional    string    body    设计者
  --detect_type
    optional    string    body    检测类型
  --dr_relation_id
    optional    string    body    关联需求编号
  --env_type
    optional    string    body    测试环境类型
  --exe_platform
    optional    string    body    执行平台
  --execute_duration
    optional    string    body    执行时长
  --execute_latest_time
    optional    string    body    最后执行时间
  --execute_param
    optional    string    body    执行参数
  --execute_parameter
    optional    string    body    执行参数
  --expect_output
    optional    string    body    期望结果
  --feature_uri
    optional    string    body    目录Uri
  --first_execute_time
    optional    string    body    第一次执行时间
  --interface_name
    optional    string    body    测试接口名
  --is_contract_testcase
    optional    integer    body    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  --is_keyword
    optional    integer    body    是否关键用例
  --keywords
    optional    string    body    关键词
  --knet_node_id
    optional    string    body    knet节点id
  --label_id
    optional    string    body    标签ID
  --label_names.[N]
    optional    array<string>    body    对外用例操作时，标签名列表
  --last_exe_author
    optional    string    body    最后一次执行用户
  --last_result
    optional    string    body    最后一次结果
  --last_result_uri
    optional    string    body    最后一次结果Uri
  --map_restrict
    optional    string    body    约束条件
  --market
    optional    string    body    apitest标记是否代码已提交
  --market_place
    optional    string    body    应用市场
  --module_id
    optional    string    body    模块ID
  --need_update_relation
    optional    string    body    是否修改关联关系
  --network_script_name
    optional    string    body    网络脚本名
  --new_created
    optional    integer    body    是否用户新增用例
  --number
    optional    string    body    用例编号
  --only_change_script
    optional    string    body    对外只更新接口用例的java脚本路径标识
  --owner
    optional    string    body    处理人
  --para_validator
    optional    string    body    区别是否从yaml中生成的用例，默认false
  --platform_type
    optional    integer    body    执行平台类型
  --preparation
    optional    string    body    前置条件
  --project_uuid
    optional    string    body    项目ID，外部使用项目ID，内部使用默认值
  --rank
    optional    integer    body    用例等级
  --region
    optional    string    body    逻辑region，外部使用公有云实际区域，内部使用默认值
  --relate_type
    optional    string    body    对外关联资源类型
  --release_dev
    optional    string    body    测试版本号
  --release_id
    optional    string    body    迭代ID
  --remark
    optional    string    body    备注
  --result_code
    optional    string    body    结果Code
  --scene_flag
    optional    string    body    场景标识
  --service_type
    optional    integer    body    服务类型
  --snp_no
    optional    string    body    网络问题ID
  --stage
    optional    string    body    测试阶段
  --status_code
    optional    string    body    状态Code
  --steps.[N].expect_result
    optional    string    body    预期结果
  --steps.[N].step_actual
    optional    string    body    步骤的实际结果
  --steps.[N].step_result
    optional    string    body    步骤结果
  --steps.[N].test_step
    optional    string    body    测试步骤
  --svn_script_path
    optional    string    body    脚本路径
  --tags
    optional    string    body    标签
  --test_base_num
    optional    string    body    测试基数
  --test_factor_number
    optional    string    body    测试因子编号
  --test_feature
    optional    string    body    分析领域
  --test_mind_id
    optional    string    body    脑图id
  --test_mind_url
    optional    string    body    脑图url
  --test_pattern_number
    optional    string    body    测试模式编号
  --test_step
    optional    string    body    测试步骤
  --test_type
    optional    integer    body    测试类型
  --testcase_project
    optional    string    body    测试工程
  --time_cost
    optional    number    body    总共耗时
  --to_be_auto_exec
    optional    integer    body    被自动化执行
  --version_uri
    optional    string    body    分支或者迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateVersionTestCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateVersionTestCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "activity": "1",
    "add_to_iterator": "true",
    "attachments": [
      {
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "版本搬迁_sourcePaths.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": "11kb",
        "file_type": "txt",
        "override": false,
        "override_id": "00003e34cb494be48038bbf6edcf41f7",
        "related_type": "0",
        "storage_system": "obs",
        "store_file_name": "1626680359242499375.txt",
        "system_type": "docman或testman"
      }
    ],
    "author": "张三",
    "auto_type": 1,
    "automatically_executed": 1,
    "base_flag": "true",
    "be_auto_type_time": "string",
    "case_type": 0,
    "cloud_carrier": "市场",
    "commit_url": "string",
    "compare_number": "api",
    "creation_version_uri": "001rvc8k178",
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
    "env_type": "API_h8eXDPryNiOsEBGvSG32",
    "exe_platform": "apitest",
    "execute_duration": "00:00:09",
    "execute_latest_time": "string",
    "execute_param": "6",
    "execute_parameter": "{a:123,b:456,c:'edit'}",
    "expect_output": "用例结果为pass",
    "feature_uri": "004sobn0n0t1",
    "first_execute_time": "string",
    "interface_name": "DtsInfoByNoPOST",
    "is_contract_testcase": 1,
    "is_keyword": 1,
    "keywords": "用例",
    "knet_node_id": "id",
    "label_id": "46a5dbfd770f445da87b1a50ee37a86b",
    "label_names": [
      {}
    ],
    "last_exe_author": "李四",
    "last_result": "Unavailable",
    "last_result_uri": "001snptba6m1",
    "map_restrict": "api",
    "market": "1",
    "market_place": "marketplace",
    "module_id": "60ace553eaf7c955f8cf1615",
    "name": "用例",
    "need_update_relation": "true",
    "network_script_name": "scripts.runs.CheckTestHomePage.java",
    "new_created": 1,
    "number": "用例编号:-Copy-bbe028df",
    "only_change_script": "true",
    "owner": "zhaoxu001",
    "para_validator": "true",
    "platform_type": 0,
    "preparation": "拥有测试权限",
    "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
    "rank": 2,
    "region": "cn-north-7",
    "relate_type": "requirement",
    "release_dev": "fd89a8d9dce64c54ade3d7fc9d6cd2dd",
    "release_id": "9374510",
    "remark": "3",
    "result_code": "4sfsd82e",
    "scene_flag": "Debugging Case",
    "service_type": 3,
    "snp_no": "DTS999999AAAA9999",
    "stage": "3",
    "status_code": "4sfsd82e",
    "steps": [
      {
        "expect_result": "\u003cp\u003e预期结果：\u003c/p\u003e",
        "step_actual": "\u003cp\u003e实际结果：\u003c/p\u003e",
        "step_result": "\u003cp\u003e步骤结果：\u003c/p\u003e",
        "test_step": "\u003cp\u003e步骤描述：\u003c/p\u003e"
      }
    ],
    "svn_script_path": "ApiTest/Test(API)_Alpha/src/scripts/user/script.java",
    "tags": "aa,bb",
    "test_base_num": "12",
    "test_factor_number": "4sfsd82e",
    "test_feature": "市场",
    "test_mind_id": "402882e172c12ee60172c1b4642900c99",
    "test_mind_url": "string",
    "test_pattern_number": "402882e",
    "test_step": "1、点击自动化测试",
    "test_type": 0,
    "testcase_project": "1",
    "time_cost": 5000,
    "to_be_auto_exec": 0,
    "version_uri": "932opbu6aaf"
  },
  "path": {
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateVersionTestCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    资源URI
  result.value.type
    string    资源类型
  result.value.author
    string    创建人
  result.value.name
    string    名称
  result.value.rank
    integer    级别
  result.value.preparation
    string    前置条件
  result.value.remark
    string    备注
  result.value.stage
    string    测试阶段
  result.value.activity
    string    测试类型
  result.value.keywords
    string    关键词
  result.value.market
    string    apitest标记是否代码已提交
  result.value.designer
    string    设计者
  result.value.tags
    string    标签
  result.value.execute_parameter
    string    执行参数
  result.value.region
    string    逻辑region
  result.value.owner
    string    处理人id，IteratorTestCase字段
  result.value.last_modifier
    string    最后修改人
  result.value.last_modified
    string    最后修改时间
  result.value.last_modified_timestamp
    integer    修改时间时间戳
  result.value.last_change_time
    string    最后变更时间
  result.value.version_uri
    string    版本URI
  result.value.origin_uri
    string    源资源URI
  result.value.parent_uri
    string    父资源URI
  result.value.parent_path
    string    父资源路径
  result.value.creation_version_uri
    string    创建版本URI
  result.value.creation_date
    string    创建时间
  result.value.creation_date_timestamp
    integer    创建时间时间戳
  result.value.author_name
    string    创建人名称
  result.value.comment
    string    备注
  result.value.number
    string    编号
  result.value.case_type
    integer    用例类型
  result.value.platform_type
    integer    执行平台类型
  result.value.service_type
    integer    服务类型
  result.value.service_type_name
    string    服务类型名称
  result.value.test_type
    integer    测试类型
  result.value.test_type_name
    string    测试类型名称
  result.value.design_note
    string    设计描述
  result.value.test_step
    string    测试步骤
  result.value.expect_output
    string    期望结果
  result.value.env_type
    string    测试环境类型
  result.value.exe_platform
    string    执行平台
  result.value.testcase_project
    string    测试工程
  result.value.svn_script_path
    string    脚本路径
  result.value.map_restrict
    string    约束条件
  result.value.network_script_name
    string    网络脚本名
  result.value.auto_type
    integer    自动化类型，非自动化:0, 是自动化:1
  result.value.to_be_auto_exec
    integer    被自动化执行
  result.value.last_result
    string    最后一次结果
  result.value.last_result_uri
    string    最后一次结果Uri
  result.value.feature_uri
    string    目录Uri
  result.value.feature_name
    string    目录名称
  result.value.interface_name
    string    测试接口名
  result.value.snp_no
    string    网络问题ID
  result.value.dr_relation_id
    string    关联需求编号
  result.value.issue_name
    string    需求名称
  result.value.test_base_num
    string    测试基数
  result.value.automatically_executed
    integer    是否被自动化执行
  result.value.first_execute_time
    string    第一次执行时间
  result.value.detect_type
    string    检测类型
  result.value.execute_param
    string    执行参数
  result.value.test_feature
    string    分析领域
  result.value.is_contract_testcase
    integer    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  result.value.time_cost
    number    总共耗时
  result.value.be_auto_type_time
    string    记录用例由非自动化变为自动化类型的时间
  result.value.compare_number
    string    配对用例编号
  result.value.scene_flag
    string    场景标识
  result.value.base_flag
    string    场景标识
  result.value.para_validator
    string    区别是否从yaml中生成的用例，默认false
  result.value.knet_node_id
    string    knet节点id
  result.value.last_exe_author
    string    最后一次执行用户
  result.value.cloud_carrier
    string    运营商
  result.value.market_place
    string    应用市场
  result.value.test_mind_id
    string    脑图id
  result.value.test_mind_url
    string    脑图url
  result.value.commit_url
    string    git提交url
  result.value.test_pattern_number
    string    测试模式编号
  result.value.test_factor_number
    string    测试因子编号
  result.value.status_code
    string    状态Code
  result.value.result_code
    string    结果Code
  result.value.release_id
    string    迭代ID
  result.value.label_id
    string    标签ID
  result.value.labels.[N].uri
    string    uri主键
  result.value.labels.[N].region
    string    逻辑region
  result.value.labels.[N].label_name
    string    标签名称
  result.value.labels.[N].service_type
    string    服务类型
  result.value.labels.[N].resource_type
    string    所属资源类型（TestCase：用例，Task：测试套）
  result.value.labels.[N].project_id
    string    项目ID
  result.value.module_id
    string    模块ID
  result.value.module_name
    string    模块名称
  result.value.module_path
    string    模块path
  result.value.module_path_name
    string    模块路径名称
  result.value.execute_latest_time
    string    最后执行时间
  result.value.execute_duration
    string    执行时长
  result.value.execute_times
    integer    执行次数
  result.value.is_keyword
    integer    是否关键用例
  result.value.release_dev
    string    测试版本号
  result.value.new_created
    string    是否用户新增用例
  result.value.project_uuid
    string    项目ID
  result.value.creation_version_name
    string    创建版本名称，原逻辑marshall添加字段
  result.value.feature_path
    string    特性路径，原逻辑marshall添加字段
  result.value.testcase_uri
    string    实体用例Uri，IteratorTestCase字段
  result.value.owner_name
    string    处理人名称
  result.value.iterator_case_uri
    string    迭代用例Uri，IteratorTestCase字段
  result.value.script_link
    string    脚本链接scriptLink
  result.value.custom_field_1
    string    自定义字段1
  result.value.custom_field_2
    string    自定义字段2
  result.value.custom_field_3
    string    自定义字段3
  result.value.custom_field_4
    string    自定义字段4
  result.value.custom_field_5
    string    自定义字段5
  result.value.custom_field_6
    string    自定义字段6
  result.value.custom_field_7
    string    自定义字段7
  result.value.custom_field_8
    string    自定义字段8
  result.value.custom_field_9
    string    自定义字段9
  result.value.custom_field_10
    string    自定义字段10
  result.value.custom_field_11
    string    自定义字段11
  result.value.custom_field_12
    string    自定义字段12
  result.value.custom_field_13
    string    自定义字段13
  result.value.custom_field_14
    string    自定义字段14
  result.value.custom_field_15
    string    自定义字段15
  result.value.custom_field_16
    string    自定义字段16
  result.value.custom_field_17
    string    自定义字段17
  result.value.custom_field_18
    string    自定义字段18
  result.value.custom_field_19
    string    自定义字段19
  result.value.custom_field_20
    string    自定义字段20
  result.value.custom_field_21
    string    自定义字段21
  result.value.custom_field_22
    string    自定义字段22
  result.value.custom_field_23
    string    自定义字段23
  result.value.custom_field_24
    string    自定义字段24
  result.value.custom_field_25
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
    "value": {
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
