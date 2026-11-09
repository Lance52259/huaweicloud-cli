# BatchUpdateTestCasesInDiffVersion

在不同分支或者迭代下批量修改用例

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v4/batch/update/testcases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].activity
    optional    string    body    测试类型
  --[N].add_to_iterator
    optional    string    body    对外需求添加到迭代标识
  --[N].attachments.[N].doc_id
    optional    string    body    文档id
  --[N].attachments.[N].file_name
    optional    string    body    文件名
  --[N].attachments.[N].file_path
    optional    string    body    文件路径
  --[N].attachments.[N].file_size
    optional    string    body    文件大小
  --[N].attachments.[N].file_type
    optional    string    body    文件类型
  --[N].attachments.[N].override
    optional    boolean    body    附件是否要被覆盖
  --[N].attachments.[N].override_id
    optional    string    body    重复用例ID
  --[N].attachments.[N].related_type
    optional    string    body    相关类型
  --[N].attachments.[N].storage_system
    optional    string    body    区分文件存储系统
  --[N].attachments.[N].store_file_name
    optional    string    body    保存文件名
  --[N].attachments.[N].system_type
    optional    string    body    系统区分
  --[N].author
    optional    string    body    创建人
  --[N].auto_type
    optional    integer    body    自动化类型，非自动化:0, 是自动化:1
  --[N].automatically_executed
    optional    integer    body    是否被自动化执行
  --[N].base_flag
    optional    string    body    场景标识
  --[N].be_auto_type_time
    optional    string    body    记录用例由非自动化变为自动化类型的时间
  --[N].case_type
    optional    integer    body    用例类型
  --[N].cloud_carrier
    optional    string    body    运营商
  --[N].commit_url
    optional    string    body    git提交url
  --[N].compare_number
    optional    string    body    配对用例编号
  --[N].creation_version_uri
    optional    string    body    创建版本Uri
  --[N].custom_field_1
    optional    string    body    自定义字段1
  --[N].custom_field_10
    optional    string    body    自定义字段10
  --[N].custom_field_11
    optional    string    body    自定义字段11
  --[N].custom_field_12
    optional    string    body    自定义字段12
  --[N].custom_field_13
    optional    string    body    自定义字段13
  --[N].custom_field_14
    optional    string    body    自定义字段14
  --[N].custom_field_15
    optional    string    body    自定义字段15
  --[N].custom_field_16
    optional    string    body    自定义字段16
  --[N].custom_field_17
    optional    string    body    自定义字段17
  --[N].custom_field_18
    optional    string    body    自定义字段18
  --[N].custom_field_19
    optional    string    body    自定义字段19
  --[N].custom_field_2
    optional    string    body    自定义字段2
  --[N].custom_field_20
    optional    string    body    自定义字段20
  --[N].custom_field_21
    optional    string    body    自定义字段21
  --[N].custom_field_22
    optional    string    body    自定义字段22
  --[N].custom_field_23
    optional    string    body    自定义字段23
  --[N].custom_field_24
    optional    string    body    自定义字段24
  --[N].custom_field_25
    optional    string    body    自定义字段25
  --[N].custom_field_3
    optional    string    body    自定义字段3
  --[N].custom_field_4
    optional    string    body    自定义字段4
  --[N].custom_field_5
    optional    string    body    自定义字段5
  --[N].custom_field_6
    optional    string    body    自定义字段6
  --[N].custom_field_7
    optional    string    body    自定义字段7
  --[N].custom_field_8
    optional    string    body    自定义字段8
  --[N].custom_field_9
    optional    string    body    自定义字段9
  --[N].design_note
    optional    string    body    设计描述
  --[N].designer
    optional    string    body    设计者
  --[N].detect_type
    optional    string    body    检测类型
  --[N].dr_relation_id
    optional    string    body    关联需求编号
  --[N].env_type
    optional    string    body    测试环境类型
  --[N].exe_platform
    optional    string    body    执行平台
  --[N].execute_duration
    optional    string    body    执行时长
  --[N].execute_latest_time
    optional    string    body    最后执行时间
  --[N].execute_param
    optional    string    body    执行参数
  --[N].execute_parameter
    optional    string    body    执行参数
  --[N].expect_output
    optional    string    body    期望结果
  --[N].feature_uri
    optional    string    body    目录Uri
  --[N].first_execute_time
    optional    string    body    第一次执行时间
  --[N].interface_name
    optional    string    body    测试接口名
  --[N].is_contract_testcase
    optional    integer    body    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  --[N].is_keyword
    optional    integer    body    是否关键用例
  --[N].keywords
    optional    string    body    关键词
  --[N].knet_node_id
    optional    string    body    knet节点id
  --[N].label_id
    optional    string    body    标签ID
  --[N].label_names.[N]
    optional    array<string>    body    对外用例操作时，标签名列表
  --[N].last_exe_author
    optional    string    body    最后一次执行用户
  --[N].last_result
    optional    string    body    最后一次结果
  --[N].last_result_uri
    optional    string    body    最后一次结果Uri
  --[N].map_restrict
    optional    string    body    约束条件
  --[N].market
    optional    string    body    apitest标记是否代码已提交
  --[N].market_place
    optional    string    body    应用市场
  --[N].module_id
    optional    string    body    模块ID
  --[N].name
    optional    string    body    名称
  --[N].need_update_relation
    optional    string    body    是否修改关联关系
  --[N].network_script_name
    optional    string    body    网络脚本名
  --[N].new_created
    optional    integer    body    是否用户新增用例
  --[N].number
    optional    string    body    用例编号
  --[N].only_change_script
    optional    string    body    对外只更新接口用例的java脚本路径标识
  --[N].owner
    optional    string    body    处理人
  --[N].para_validator
    optional    string    body    区别是否从yaml中生成的用例，默认false
  --[N].platform_type
    optional    integer    body    执行平台类型
  --[N].preparation
    optional    string    body    前置条件
  --[N].project_uuid
    optional    string    body    项目ID，外部使用项目ID，内部使用默认值
  --[N].rank
    optional    integer    body    用例等级
  --[N].region
    optional    string    body    逻辑region，外部使用公有云实际区域，内部使用默认值
  --[N].relate_type
    optional    string    body    对外关联资源类型
  --[N].release_dev
    optional    string    body    测试版本号
  --[N].release_id
    optional    string    body    迭代ID
  --[N].remark
    optional    string    body    备注
  --[N].result_code
    optional    string    body    结果Code
  --[N].scene_flag
    optional    string    body    场景标识
  --[N].service_type
    optional    integer    body    服务类型
  --[N].snp_no
    optional    string    body    网络问题ID
  --[N].stage
    optional    string    body    测试阶段
  --[N].status_code
    optional    string    body    状态Code
  --[N].steps.[N].expect_result
    optional    string    body    预期结果
  --[N].steps.[N].step_actual
    optional    string    body    步骤的实际结果
  --[N].steps.[N].step_result
    optional    string    body    步骤结果
  --[N].steps.[N].test_step
    optional    string    body    测试步骤
  --[N].svn_script_path
    optional    string    body    脚本路径
  --[N].tags
    optional    string    body    标签
  --[N].test_base_num
    optional    string    body    测试基数
  --[N].test_factor_number
    optional    string    body    测试因子编号
  --[N].test_feature
    optional    string    body    分析领域
  --[N].test_mind_id
    optional    string    body    脑图id
  --[N].test_mind_url
    optional    string    body    脑图url
  --[N].test_pattern_number
    optional    string    body    测试模式编号
  --[N].test_step
    optional    string    body    测试步骤
  --[N].test_type
    optional    integer    body    测试类型
  --[N].testcase_project
    optional    string    body    测试工程
  --[N].time_cost
    optional    number    body    总共耗时
  --[N].to_be_auto_exec
    optional    integer    body    被自动化执行
  --[N].version_uri
    optional    string    body    分支或者迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --skeleton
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
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    ok|failed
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
  result.value.success_list.[N].uri
    string    资源URI
  result.value.success_list.[N].type
    string    资源类型
  result.value.success_list.[N].author
    string    创建人
  result.value.success_list.[N].name
    string    名称
  result.value.success_list.[N].rank
    integer    级别
  result.value.success_list.[N].preparation
    string    前置条件
  result.value.success_list.[N].remark
    string    备注
  result.value.success_list.[N].stage
    string    测试阶段
  result.value.success_list.[N].activity
    string    测试类型
  result.value.success_list.[N].keywords
    string    关键词
  result.value.success_list.[N].market
    string    apitest标记是否代码已提交
  result.value.success_list.[N].designer
    string    设计者
  result.value.success_list.[N].tags
    string    标签
  result.value.success_list.[N].execute_parameter
    string    执行参数
  result.value.success_list.[N].region
    string    逻辑region
  result.value.success_list.[N].owner
    string    处理人id，IteratorTestCase字段
  result.value.success_list.[N].last_modifier
    string    最后修改人
  result.value.success_list.[N].last_modified
    string    最后修改时间
  result.value.success_list.[N].last_modified_timestamp
    integer    修改时间时间戳
  result.value.success_list.[N].last_change_time
    string    最后变更时间
  result.value.success_list.[N].version_uri
    string    版本URI
  result.value.success_list.[N].origin_uri
    string    源资源URI
  result.value.success_list.[N].parent_uri
    string    父资源URI
  result.value.success_list.[N].parent_path
    string    父资源路径
  result.value.success_list.[N].creation_version_uri
    string    创建版本URI
  result.value.success_list.[N].creation_date
    string    创建时间
  result.value.success_list.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.success_list.[N].author_name
    string    创建人名称
  result.value.success_list.[N].comment
    string    备注
  result.value.success_list.[N].number
    string    编号
  result.value.success_list.[N].case_type
    integer    用例类型
  result.value.success_list.[N].platform_type
    integer    执行平台类型
  result.value.success_list.[N].service_type
    integer    服务类型
  result.value.success_list.[N].service_type_name
    string    服务类型名称
  result.value.success_list.[N].test_type
    integer    测试类型
  result.value.success_list.[N].test_type_name
    string    测试类型名称
  result.value.success_list.[N].design_note
    string    设计描述
  result.value.success_list.[N].test_step
    string    测试步骤
  result.value.success_list.[N].expect_output
    string    期望结果
  result.value.success_list.[N].env_type
    string    测试环境类型
  result.value.success_list.[N].exe_platform
    string    执行平台
  result.value.success_list.[N].testcase_project
    string    测试工程
  result.value.success_list.[N].svn_script_path
    string    脚本路径
  result.value.success_list.[N].map_restrict
    string    约束条件
  result.value.success_list.[N].network_script_name
    string    网络脚本名
  result.value.success_list.[N].auto_type
    integer    自动化类型，非自动化:0, 是自动化:1
  result.value.success_list.[N].to_be_auto_exec
    integer    被自动化执行
  result.value.success_list.[N].last_result
    string    最后一次结果
  result.value.success_list.[N].last_result_uri
    string    最后一次结果Uri
  result.value.success_list.[N].feature_uri
    string    目录Uri
  result.value.success_list.[N].feature_name
    string    目录名称
  result.value.success_list.[N].interface_name
    string    测试接口名
  result.value.success_list.[N].snp_no
    string    网络问题ID
  result.value.success_list.[N].dr_relation_id
    string    关联需求编号
  result.value.success_list.[N].issue_name
    string    需求名称
  result.value.success_list.[N].test_base_num
    string    测试基数
  result.value.success_list.[N].automatically_executed
    integer    是否被自动化执行
  result.value.success_list.[N].first_execute_time
    string    第一次执行时间
  result.value.success_list.[N].detect_type
    string    检测类型
  result.value.success_list.[N].execute_param
    string    执行参数
  result.value.success_list.[N].test_feature
    string    分析领域
  result.value.success_list.[N].is_contract_testcase
    integer    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  result.value.success_list.[N].time_cost
    number    总共耗时
  result.value.success_list.[N].be_auto_type_time
    string    记录用例由非自动化变为自动化类型的时间
  result.value.success_list.[N].compare_number
    string    配对用例编号
  result.value.success_list.[N].scene_flag
    string    场景标识
  result.value.success_list.[N].base_flag
    string    场景标识
  result.value.success_list.[N].para_validator
    string    区别是否从yaml中生成的用例，默认false
  result.value.success_list.[N].knet_node_id
    string    knet节点id
  result.value.success_list.[N].last_exe_author
    string    最后一次执行用户
  result.value.success_list.[N].cloud_carrier
    string    运营商
  result.value.success_list.[N].market_place
    string    应用市场
  result.value.success_list.[N].test_mind_id
    string    脑图id
  result.value.success_list.[N].test_mind_url
    string    脑图url
  result.value.success_list.[N].commit_url
    string    git提交url
  result.value.success_list.[N].test_pattern_number
    string    测试模式编号
  result.value.success_list.[N].test_factor_number
    string    测试因子编号
  result.value.success_list.[N].status_code
    string    状态Code
  result.value.success_list.[N].result_code
    string    结果Code
  result.value.success_list.[N].release_id
    string    迭代ID
  result.value.success_list.[N].label_id
    string    标签ID
  result.value.success_list.[N].labels.[N].uri
    string    uri主键
  result.value.success_list.[N].labels.[N].region
    string    逻辑region
  result.value.success_list.[N].labels.[N].label_name
    string    标签名称
  result.value.success_list.[N].labels.[N].service_type
    string    服务类型
  result.value.success_list.[N].labels.[N].resource_type
    string    所属资源类型（TestCase：用例，Task：测试套）
  result.value.success_list.[N].labels.[N].project_id
    string    项目ID
  result.value.success_list.[N].module_id
    string    模块ID
  result.value.success_list.[N].module_name
    string    模块名称
  result.value.success_list.[N].module_path
    string    模块path
  result.value.success_list.[N].module_path_name
    string    模块路径名称
  result.value.success_list.[N].execute_latest_time
    string    最后执行时间
  result.value.success_list.[N].execute_duration
    string    执行时长
  result.value.success_list.[N].execute_times
    integer    执行次数
  result.value.success_list.[N].is_keyword
    integer    是否关键用例
  result.value.success_list.[N].release_dev
    string    测试版本号
  result.value.success_list.[N].new_created
    string    是否用户新增用例
  result.value.success_list.[N].project_uuid
    string    项目ID
  result.value.success_list.[N].creation_version_name
    string    创建版本名称，原逻辑marshall添加字段
  result.value.success_list.[N].feature_path
    string    特性路径，原逻辑marshall添加字段
  result.value.success_list.[N].testcase_uri
    string    实体用例Uri，IteratorTestCase字段
  result.value.success_list.[N].owner_name
    string    处理人名称
  result.value.success_list.[N].iterator_case_uri
    string    迭代用例Uri，IteratorTestCase字段
  result.value.success_list.[N].script_link
    string    脚本链接scriptLink
  result.value.success_list.[N].custom_field_1
    string    自定义字段1
  result.value.success_list.[N].custom_field_2
    string    自定义字段2
  result.value.success_list.[N].custom_field_3
    string    自定义字段3
  result.value.success_list.[N].custom_field_4
    string    自定义字段4
  result.value.success_list.[N].custom_field_5
    string    自定义字段5
  result.value.success_list.[N].custom_field_6
    string    自定义字段6
  result.value.success_list.[N].custom_field_7
    string    自定义字段7
  result.value.success_list.[N].custom_field_8
    string    自定义字段8
  result.value.success_list.[N].custom_field_9
    string    自定义字段9
  result.value.success_list.[N].custom_field_10
    string    自定义字段10
  result.value.success_list.[N].custom_field_11
    string    自定义字段11
  result.value.success_list.[N].custom_field_12
    string    自定义字段12
  result.value.success_list.[N].custom_field_13
    string    自定义字段13
  result.value.success_list.[N].custom_field_14
    string    自定义字段14
  result.value.success_list.[N].custom_field_15
    string    自定义字段15
  result.value.success_list.[N].custom_field_16
    string    自定义字段16
  result.value.success_list.[N].custom_field_17
    string    自定义字段17
  result.value.success_list.[N].custom_field_18
    string    自定义字段18
  result.value.success_list.[N].custom_field_19
    string    自定义字段19
  result.value.success_list.[N].custom_field_20
    string    自定义字段20
  result.value.success_list.[N].custom_field_21
    string    自定义字段21
  result.value.success_list.[N].custom_field_22
    string    自定义字段22
  result.value.success_list.[N].custom_field_23
    string    自定义字段23
  result.value.success_list.[N].custom_field_24
    string    自定义字段24
  result.value.success_list.[N].custom_field_25
    string    自定义字段25
  result.value.failed_list.[N].steps.[N].test_step
    string    测试步骤
  result.value.failed_list.[N].steps.[N].expect_result
    string    预期结果
  result.value.failed_list.[N].steps.[N].step_actual
    string    步骤的实际结果
  result.value.failed_list.[N].steps.[N].step_result
    string    步骤结果
  result.value.failed_list.[N].attachments.[N].override
    boolean    附件是否要被覆盖
  result.value.failed_list.[N].attachments.[N].doc_id
    string    文档id
  result.value.failed_list.[N].attachments.[N].file_name
    string    文件名
  result.value.failed_list.[N].attachments.[N].file_path
    string    文件路径
  result.value.failed_list.[N].attachments.[N].file_type
    string    文件类型
  result.value.failed_list.[N].attachments.[N].file_size
    string    文件大小
  result.value.failed_list.[N].attachments.[N].override_id
    string    重复用例ID
  result.value.failed_list.[N].attachments.[N].related_type
    string    相关类型
  result.value.failed_list.[N].attachments.[N].store_file_name
    string    保存文件名
  result.value.failed_list.[N].attachments.[N].system_type
    string    系统区分
  result.value.failed_list.[N].attachments.[N].storage_system
    string    区分文件存储系统
  result.value.failed_list.[N].author
    string    创建人
  result.value.failed_list.[N].name
    string    名称
  result.value.failed_list.[N].rank
    integer    用例等级
  result.value.failed_list.[N].owner
    string    处理人
  result.value.failed_list.[N].preparation
    string    前置条件
  result.value.failed_list.[N].remark
    string    备注
  result.value.failed_list.[N].stage
    string    测试阶段
  result.value.failed_list.[N].activity
    string    测试类型
  result.value.failed_list.[N].keywords
    string    关键词
  result.value.failed_list.[N].market
    string    apitest标记是否代码已提交
  result.value.failed_list.[N].designer
    string    设计者
  result.value.failed_list.[N].tags
    string    标签
  result.value.failed_list.[N].region
    string    逻辑region，外部使用公有云实际区域，内部使用默认值
  result.value.failed_list.[N].relate_type
    string    对外关联资源类型
  result.value.failed_list.[N].service_type
    integer    服务类型
  result.value.failed_list.[N].only_change_script
    string    对外只更新接口用例的java脚本路径标识
  result.value.failed_list.[N].add_to_iterator
    string    对外需求添加到迭代标识
  result.value.failed_list.[N].need_update_relation
    string    是否修改关联关系
  result.value.failed_list.[N].creation_version_uri
    string    创建版本Uri
  result.value.failed_list.[N].number
    string    用例编号
  result.value.failed_list.[N].case_type
    integer    用例类型
  result.value.failed_list.[N].platform_type
    integer    执行平台类型
  result.value.failed_list.[N].test_type
    integer    测试类型
  result.value.failed_list.[N].design_note
    string    设计描述
  result.value.failed_list.[N].test_step
    string    测试步骤
  result.value.failed_list.[N].expect_output
    string    期望结果
  result.value.failed_list.[N].env_type
    string    测试环境类型
  result.value.failed_list.[N].exe_platform
    string    执行平台
  result.value.failed_list.[N].testcase_project
    string    测试工程
  result.value.failed_list.[N].svn_script_path
    string    脚本路径
  result.value.failed_list.[N].map_restrict
    string    约束条件
  result.value.failed_list.[N].network_script_name
    string    网络脚本名
  result.value.failed_list.[N].auto_type
    integer    自动化类型，非自动化:0, 是自动化:1
  result.value.failed_list.[N].to_be_auto_exec
    integer    被自动化执行
  result.value.failed_list.[N].last_result
    string    最后一次结果
  result.value.failed_list.[N].last_result_uri
    string    最后一次结果Uri
  result.value.failed_list.[N].feature_uri
    string    目录Uri
  result.value.failed_list.[N].interface_name
    string    测试接口名
  result.value.failed_list.[N].snp_no
    string    网络问题ID
  result.value.failed_list.[N].dr_relation_id
    string    关联需求编号
  result.value.failed_list.[N].test_base_num
    string    测试基数
  result.value.failed_list.[N].automatically_executed
    integer    是否被自动化执行
  result.value.failed_list.[N].first_execute_time
    string    第一次执行时间
  result.value.failed_list.[N].detect_type
    string    检测类型
  result.value.failed_list.[N].execute_param
    string    执行参数
  result.value.failed_list.[N].test_feature
    string    分析领域
  result.value.failed_list.[N].is_contract_testcase
    integer    是否是契约用例，0:表示非契约用例, 1：表示契约用例
  result.value.failed_list.[N].time_cost
    number    总共耗时
  result.value.failed_list.[N].custom_field_1
    string    自定义字段1
  result.value.failed_list.[N].custom_field_2
    string    自定义字段2
  result.value.failed_list.[N].custom_field_3
    string    自定义字段3
  result.value.failed_list.[N].custom_field_4
    string    自定义字段4
  result.value.failed_list.[N].custom_field_5
    string    自定义字段5
  result.value.failed_list.[N].custom_field_6
    string    自定义字段6
  result.value.failed_list.[N].custom_field_7
    string    自定义字段7
  result.value.failed_list.[N].custom_field_8
    string    自定义字段8
  result.value.failed_list.[N].custom_field_9
    string    自定义字段9
  result.value.failed_list.[N].custom_field_10
    string    自定义字段10
  result.value.failed_list.[N].custom_field_11
    string    自定义字段11
  result.value.failed_list.[N].custom_field_12
    string    自定义字段12
  result.value.failed_list.[N].custom_field_13
    string    自定义字段13
  result.value.failed_list.[N].custom_field_14
    string    自定义字段14
  result.value.failed_list.[N].custom_field_15
    string    自定义字段15
  result.value.failed_list.[N].custom_field_16
    string    自定义字段16
  result.value.failed_list.[N].custom_field_17
    string    自定义字段17
  result.value.failed_list.[N].custom_field_18
    string    自定义字段18
  result.value.failed_list.[N].custom_field_19
    string    自定义字段19
  result.value.failed_list.[N].custom_field_20
    string    自定义字段20
  result.value.failed_list.[N].custom_field_21
    string    自定义字段21
  result.value.failed_list.[N].custom_field_22
    string    自定义字段22
  result.value.failed_list.[N].custom_field_23
    string    自定义字段23
  result.value.failed_list.[N].custom_field_24
    string    自定义字段24
  result.value.failed_list.[N].custom_field_25
    string    自定义字段25
  result.value.failed_list.[N].be_auto_type_time
    string    记录用例由非自动化变为自动化类型的时间
  result.value.failed_list.[N].compare_number
    string    配对用例编号
  result.value.failed_list.[N].scene_flag
    string    场景标识
  result.value.failed_list.[N].base_flag
    string    场景标识
  result.value.failed_list.[N].para_validator
    string    区别是否从yaml中生成的用例，默认false
  result.value.failed_list.[N].knet_node_id
    string    knet节点id
  result.value.failed_list.[N].last_exe_author
    string    最后一次执行用户
  result.value.failed_list.[N].cloud_carrier
    string    运营商
  result.value.failed_list.[N].market_place
    string    应用市场
  result.value.failed_list.[N].test_mind_id
    string    脑图id
  result.value.failed_list.[N].test_mind_url
    string    脑图url
  result.value.failed_list.[N].commit_url
    string    git提交url
  result.value.failed_list.[N].test_pattern_number
    string    测试模式编号
  result.value.failed_list.[N].test_factor_number
    string    测试因子编号
  result.value.failed_list.[N].status_code
    string    状态Code
  result.value.failed_list.[N].result_code
    string    结果Code
  result.value.failed_list.[N].release_id
    string    迭代ID
  result.value.failed_list.[N].label_id
    string    标签ID
  result.value.failed_list.[N].label_names.[N]
    array<string>    对外用例操作时，标签名列表
  result.value.failed_list.[N].module_id
    string    模块ID
  result.value.failed_list.[N].execute_latest_time
    string    最后执行时间
  result.value.failed_list.[N].execute_duration
    string    执行时长
  result.value.failed_list.[N].is_keyword
    integer    是否关键用例
  result.value.failed_list.[N].release_dev
    string    测试版本号
  result.value.failed_list.[N].new_created
    integer    是否用户新增用例
  result.value.failed_list.[N].execute_parameter
    string    执行参数
  result.value.failed_list.[N].project_uuid
    string    项目ID，外部使用项目ID，内部使用默认值
  result.value.failed_list.[N].version_uri
    string    分支或者迭代uri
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
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。definitionsdefinitions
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
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "tester",
      "comment": "备注",
      "creation_date": "string",
      "creation_date_timestamp": 1660617231016,
      "creation_version_uri": "001s16gt68e",
      "failed_list": [],
      "last_change_time": "string",
      "last_modified": "string",
      "last_modified_timestamp": 1660617231016,
      "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
      "name": "名称",
      "number": "编号",
      "origin_uri": "001rv5i9u14",
      "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
      "parent_uri": "001s16gt68e",
      "rank": 1,
      "success_list": [],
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
