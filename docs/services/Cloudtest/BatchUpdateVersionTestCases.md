# BatchUpdateVersionTestCases

批量更新用例属性

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /GT3KServer/v4/{{project_id}}/testcases/batch-update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --case_id_list.[N]
    optional    array<string>    body    批量更新用例id列表
  --case_list.[N].case_id
    optional    string    body    用例id
  --case_list.[N].script_url
    optional    string    body    脚本路径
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

执行 `hcloud Cloudtest BatchUpdateVersionTestCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchUpdateVersionTestCases --skeleton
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
    "case_id_list": [
      {}
    ],
    "case_list": [
      {
        "case_id": "000035079a3546d0b41372990a3174e4",
        "script_url": "ApiTest/xboard-ed0b3ec3f45844ed8d17da298ea187e7_alpha/src/scripts/user/Case_57538cdbef4f48a7b77e37aab8dfb07e_1.java"
      }
    ],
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
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest BatchUpdateVersionTestCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.id
    string    CTS需要返回资源id
  result.value.name
    string    CTS需要返回资源name
  result.value.success_list.[N]
    array<string>    成功批量更新用例的id列表
  result.value.failed_list.[N]
    array<string>    没有批量更新用例的id列表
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
      "failed_list": [
        "00000a5a97de4adf999f4717bb48fd29",
        "00000d98db654d779fb90fc88f12902e"
      ],
      "id": "000004de0c354920b6f7a8f2319a5469",
      "name": "样例功能用例 ",
      "success_list": [
        "000004de0c354920b6f7a8f2319a5469",
        "00000a1d724342bfba8e0833290ae25e"
      ]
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
