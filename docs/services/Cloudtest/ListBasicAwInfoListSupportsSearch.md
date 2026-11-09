# ListBasicAwInfoListSupportsSearch

分页获取工程BasicAW列表（含目录）

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/aw-cata/aw-info-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page_no
    required    string    query    当前页数
  --page_size
    required    string    query    每页多少记录
  --parent_id
    optional    string    query    父目录ID
  --search_type
    optional    string    body    过滤类型
  --search_value
    optional    string    body    过滤条件
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListBasicAwInfoListSupportsSearch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListBasicAwInfoListSupportsSearch --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "search_type": "string",
    "search_value": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "page_no": "value",
    "page_size": "value",
    "parent_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListBasicAwInfoListSupportsSearch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  error.code
    string    错误码
  error.detail.page_list.[N].aw_code
    string    aw代码, hasCode为1时有效
  error.detail.page_list.[N].aw_description
    string    模板描述
  error.detail.page_list.[N].aw_ins_list.[N].alias_runaw
    string    AW内容描述字段
  error.detail.page_list.[N].aw_ins_list.[N].authentication_info.access_key
    string    访问密钥
  error.detail.page_list.[N].aw_ins_list.[N].authentication_info.secret_key
    string    私钥
  error.detail.page_list.[N].aw_ins_list.[N].authentication_type
    string    认证类型,0-无认证;1-aksk认证
  error.detail.page_list.[N].aw_ins_list.[N].aw_description
    string    脚本模板描述信息，在用例更新时添加
  error.detail.page_list.[N].aw_ins_list.[N].aw_id
    string    aw id
  error.detail.page_list.[N].aw_ins_list.[N].aw_type
    integer    aw类型 0-setup;1-test;2-teardown
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_code
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_description
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_mark
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_operationid
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_tags
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_type
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.aw_uniqueid
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.by_order
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.create_time
    string    创建时间
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.create_time_stamp
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.create_time_string
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.create_user
    string    创建人
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.create_user_id
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.delete_time
    string    更新时间
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.delete_user
    string    删除人
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.description
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.dft_check_point_list.[N]
    array<object>    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.dft_custom_header.[N]
    array<object>    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.dft_retry_interval
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.dft_retry_times
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.dft_variable_list.[N]
    array<object>    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.extra_info
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.group_name
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.has_code
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.id
    string    id
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.import_package.[N]
    array<string>    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.interface_label
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.is_favorite
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.method
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.name
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.nameView
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.origin_project
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.param_type_and_dft_value.[N]
    array<object>    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.project_id
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.protocol_type
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.public_aw_lib
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.public_aw_lib_id
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.region
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.return_type
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.root_id
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.source
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.special_type
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.tmssCaseNumber
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.tmss_case_id
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.update_time
    string    更新时间
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.update_time_stamp
    integer    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.update_time_string
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.update_user
    string    更新人
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.warningMsg
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].basic_aw.yamlName
    string    -
  error.detail.page_list.[N].aw_ins_list.[N].body_param_type
    string    instance的参数body体类型：form/text
  error.detail.page_list.[N].aw_ins_list.[N].by_order
    integer    顺序
  error.detail.page_list.[N].aw_ins_list.[N].changeSign
    integer    change sign
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].comparison
    string    运算符
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].description
    string    描述信息
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].property
    string    属性名称
  error.detail.page_list.[N].aw_ins_list.[N].check_point_list.[N].value
    string    值
  error.detail.page_list.[N].aw_ins_list.[N].condition_statement
    string    条件语句
  error.detail.page_list.[N].aw_ins_list.[N].condition_type
    integer    条件类型 0-not condition;1-if begin;2-if
  error.detail.page_list.[N].aw_ins_list.[N].create_time
    string    创建时间
  error.detail.page_list.[N].aw_ins_list.[N].create_time_stamp
    integer    创建时间戳
  error.detail.page_list.[N].aw_ins_list.[N].create_time_string
    string    创建时间字符串
  error.detail.page_list.[N].aw_ins_list.[N].create_user
    string    创建人
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].defaultValue
    string    默认值
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].description
    string    aw参数描述
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].drop_down_value
    string    用于存储下拉菜单的值
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].enum_type
    string    枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].format
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].isChecked
    boolean    是否是被选中参数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.defaultValue
    string    默认值
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.enum_type
    string    枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.format
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maximum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minLength
    integer    String类型最小长度
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minimum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.pattern
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.type
    string    参数类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.message
    string    消息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.result
    string    结果
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.x_example
    string    示例
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].item.xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].maximum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].minLength
    integer    String类型最小长度
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].minimum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_id
    string    mock id
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_switch
    boolean    mock开关
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_url
    string    mock url
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].name
    string    参数名
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].pattern
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].required
    boolean    是否必需参数
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].type
    string    参数类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.message
    string    消息
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.result
    string    结果
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.x_example
    string    示例
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].custom_header.[N].xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].aw_ins_list.[N].description
    string    描述
  error.detail.page_list.[N].aw_ins_list.[N].error_info.error_content
    string    错误内容的描述
  error.detail.page_list.[N].aw_ins_list.[N].error_info.error_index
    string    错误索引的描述
  error.detail.page_list.[N].aw_ins_list.[N].error_info.error_point
    string    错误点的描述
  error.detail.page_list.[N].aw_ins_list.[N].error_info.high_light
    boolean    是否高亮标识
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.childImportPackage.[N]
    array<string>    子级导入的包
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.document_link
    string    文档链接
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.http_method
    string    http请求方法
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.http_url
    string    HTTP请求的URL
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.importPackage.[N]
    array<string>    导入的包
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_id
    string    mock id
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_switch
    boolean    mock开关
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_url
    string    mock url
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].by_order
    integer    节点顺序
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].currentPermission
    string    当前人员权限
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].description
    string    参数描述
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].dynamicParam
    string    动态参数名称
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].isSensitiveInfo
    boolean    是否是敏感字段
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].name
    string    参数名称
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].node_id
    string    节点id
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].node_type
    integer    0/null-变量节点;1-目录节点
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].oldName
    string    旧名称
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].parent_node_id
    string    父节点id
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].property
    string    属性
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].regex
    string    内置函数枚举
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].type
    string    类型
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.param_dependent
    string    参数依赖
  error.detail.page_list.[N].aw_ins_list.[N].extra_info.summary
    string    摘要
  error.detail.page_list.[N].aw_ins_list.[N].from_outside
    integer    该aw是否来自外部工程 0-no;1-yes
  error.detail.page_list.[N].aw_ins_list.[N].hasLevel
    integer    level
  error.detail.page_list.[N].aw_ins_list.[N].header_array.[N]
    array<object>    -
  error.detail.page_list.[N].aw_ins_list.[N].his_script
    string    值不为null表示老的IF判断语句；值为null表示新的IF判断语句
  error.detail.page_list.[N].aw_ins_list.[N].id
    string    id
  error.detail.page_list.[N].aw_ins_list.[N].is_basic
    integer    是否模板类型测试步骤 0：自定义URL配置类型；1：模板类型测试步骤
  error.detail.page_list.[N].aw_ins_list.[N].is_contract_aw
    integer    是否是契约AW 0-否；1-yes
  error.detail.page_list.[N].aw_ins_list.[N].is_disabled
    integer    是否被禁用 0-否；1-yes
  error.detail.page_list.[N].aw_ins_list.[N].is_sectest_aw
    integer    是否是安全测试aw
  error.detail.page_list.[N].aw_ins_list.[N].level
    integer    用例级别
  error.detail.page_list.[N].aw_ins_list.[N].name
    string    名称
  error.detail.page_list.[N].aw_ins_list.[N].param_dependent
    string    参数依赖规则
  error.detail.page_list.[N].aw_ins_list.[N].param_dependent_enabled
    integer    是否启用参数依赖
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].defaultValue
    string    默认值
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].description
    string    aw参数描述
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].drop_down_value
    string    用于存储下拉菜单的值
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].enum_type
    string    枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].format
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].isChecked
    boolean    是否是被选中参数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.defaultValue
    string    默认值
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.enum_type
    string    枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.format
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maximum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minLength
    integer    String类型最小长度
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minimum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.pattern
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.type
    string    参数类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.message
    string    消息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.result
    string    结果
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.x_example
    string    示例
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maximum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minLength
    integer    String类型最小长度
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minimum
    object    -
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_id
    string    mock id
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_switch
    boolean    mock开关
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_url
    string    mock url
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].name
    string    参数名
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].pattern
    string    num和String有效
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].required
    boolean    是否必需参数
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].type
    string    参数类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.message
    string    消息
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.result
    string    结果
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.x_example
    string    示例
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].aw_ins_list.[N].projectId
    string    awinstance所在的用例\逻辑用例\组合aw所属项目,该字段是新增字段,因此部分awinstance是无值的,所以只可写该值,而不能读取该值
  error.detail.page_list.[N].aw_ins_list.[N].region
    string    区域名称
  error.detail.page_list.[N].aw_ins_list.[N].relation
    string    awId层级关系
  error.detail.page_list.[N].aw_ins_list.[N].relation_id
    string    relation id
  error.detail.page_list.[N].aw_ins_list.[N].relation_type
    integer    映射类型 1-反向删除映射;2-用例自动添加的方向删除步骤
  error.detail.page_list.[N].aw_ins_list.[N].retry_interval
    string    重试间隔时间 (ms) 为空表示不等待
  error.detail.page_list.[N].aw_ins_list.[N].retry_times
    string    重试次数
  error.detail.page_list.[N].aw_ins_list.[N].scriptName
    string    获取脚本生成时，要使用的步骤名称
  error.detail.page_list.[N].aw_ins_list.[N].service_and_stage
    string    aw所来自工程的服务名和阶段名 fromOutside为1时该值有效
  error.detail.page_list.[N].aw_ins_list.[N].special_type
    integer    测试步骤来源
  error.detail.page_list.[N].aw_ins_list.[N].update_time
    string    更新时间
  error.detail.page_list.[N].aw_ins_list.[N].update_time_stamp
    integer    更新时间戳
  error.detail.page_list.[N].aw_ins_list.[N].update_time_string
    string    更新时间字符串
  error.detail.page_list.[N].aw_ins_list.[N].update_user
    string    更新人
  error.detail.page_list.[N].aw_ins_list.[N].user_id
    string    user id
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].by_order
    integer    节点顺序
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].currentPermission
    string    当前人员权限
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].description
    string    参数描述
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].dynamicParam
    string    动态参数名称
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].name
    string    参数名称
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].node_id
    string    节点id
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].oldName
    string    旧名称
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].parent_node_id
    string    父节点id
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].property
    string    属性
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].regex
    string    内置函数枚举
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].type
    string    类型
  error.detail.page_list.[N].aw_ins_list.[N].variable_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  error.detail.page_list.[N].aw_mark
    integer    aw标记 0-normal；1-new；2-update 3-delete
  error.detail.page_list.[N].aw_operationid
    string    接口的operationId
  error.detail.page_list.[N].aw_tags
    string    接口的tags
  error.detail.page_list.[N].aw_type
    integer    AW类型1-普通aw,2-组合aw,3-导入aw
  error.detail.page_list.[N].aw_uniqueid
    string    awOperationId_awTags的拼接
  error.detail.page_list.[N].by_order
    integer    顺序
  error.detail.page_list.[N].cata_type
    integer    目录层级
  error.detail.page_list.[N].create_time
    string    创建时间
  error.detail.page_list.[N].create_time_stamp
    integer    时间戳字段
  error.detail.page_list.[N].create_time_string
    string    时间字符串
  error.detail.page_list.[N].create_user
    string    创建人
  error.detail.page_list.[N].create_user_id
    string    创建人id
  error.detail.page_list.[N].custom_aw_libs.[N].awInsId
    string    所属的AWInstance的ID
  error.detail.page_list.[N].custom_aw_libs.[N].create_time
    string    创建时间
  error.detail.page_list.[N].custom_aw_libs.[N].create_time_stamp
    integer    创建时间戳
  error.detail.page_list.[N].custom_aw_libs.[N].create_time_string
    string    创建时间字符串
  error.detail.page_list.[N].custom_aw_libs.[N].create_user
    string    创建人
  error.detail.page_list.[N].custom_aw_libs.[N].current_size
    integer    当前大小
  error.detail.page_list.[N].custom_aw_libs.[N].filePath
    string    文件路径
  error.detail.page_list.[N].custom_aw_libs.[N].id
    string    id
  error.detail.page_list.[N].custom_aw_libs.[N].name
    string    文件在系统中的名字
  error.detail.page_list.[N].custom_aw_libs.[N].originName
    string    文件的原名
  error.detail.page_list.[N].custom_aw_libs.[N].projectId
    string    项目ID
  error.detail.page_list.[N].custom_aw_libs.[N].region
    string    区域名称
  error.detail.page_list.[N].custom_aw_libs.[N].testcase_id
    string    测试用例的唯一标识符
  error.detail.page_list.[N].custom_aw_libs.[N].update_time
    string    更新时间
  error.detail.page_list.[N].custom_aw_libs.[N].update_time_stamp
    integer    更新时间戳
  error.detail.page_list.[N].custom_aw_libs.[N].update_time_string
    string    更新时间字符串
  error.detail.page_list.[N].custom_aw_libs.[N].update_user
    string    更新人
  error.detail.page_list.[N].delete_time
    string    更新时间
  error.detail.page_list.[N].delete_user
    string    删除人
  error.detail.page_list.[N].description
    string    描述
  error.detail.page_list.[N].dft_check_point_list.[N].comparison
    string    运算符
  error.detail.page_list.[N].dft_check_point_list.[N].description
    string    描述信息
  error.detail.page_list.[N].dft_check_point_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].dft_check_point_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].dft_check_point_list.[N].property
    string    属性名称
  error.detail.page_list.[N].dft_check_point_list.[N].value
    string    值
  error.detail.page_list.[N].dft_custom_header.[N].basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].dft_custom_header.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].dft_custom_header.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  error.detail.page_list.[N].dft_custom_header.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].dft_custom_header.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  error.detail.page_list.[N].dft_custom_header.[N].defaultValue
    string    默认值
  error.detail.page_list.[N].dft_custom_header.[N].description
    string    aw参数描述
  error.detail.page_list.[N].dft_custom_header.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  error.detail.page_list.[N].dft_custom_header.[N].drop_down_value
    string    用于存储下拉菜单的值
  error.detail.page_list.[N].dft_custom_header.[N].enum_type
    string    枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].format
    string    num和String有效
  error.detail.page_list.[N].dft_custom_header.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  error.detail.page_list.[N].dft_custom_header.[N].isChecked
    boolean    是否是被选中参数
  error.detail.page_list.[N].dft_custom_header.[N].is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].dft_custom_header.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  error.detail.page_list.[N].dft_custom_header.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  error.detail.page_list.[N].dft_custom_header.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  error.detail.page_list.[N].dft_custom_header.[N].item.basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].dft_custom_header.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].dft_custom_header.[N].item.defaultValue
    string    默认值
  error.detail.page_list.[N].dft_custom_header.[N].item.enum_type
    string    枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].item.enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].item.format
    string    num和String有效
  error.detail.page_list.[N].dft_custom_header.[N].item.is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].dft_custom_header.[N].item.maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].dft_custom_header.[N].item.maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].dft_custom_header.[N].item.maximum
    object    -
  error.detail.page_list.[N].dft_custom_header.[N].item.minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].dft_custom_header.[N].item.minLength
    integer    String类型最小长度
  error.detail.page_list.[N].dft_custom_header.[N].item.minimum
    object    -
  error.detail.page_list.[N].dft_custom_header.[N].item.pattern
    string    num和String有效
  error.detail.page_list.[N].dft_custom_header.[N].item.type
    string    参数类型
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.message
    string    消息
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.result
    string    结果
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].dft_custom_header.[N].item.validate_rule.x_example
    string    示例
  error.detail.page_list.[N].dft_custom_header.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].item.xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].dft_custom_header.[N].maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].dft_custom_header.[N].maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].dft_custom_header.[N].maximum
    object    -
  error.detail.page_list.[N].dft_custom_header.[N].minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].dft_custom_header.[N].minLength
    integer    String类型最小长度
  error.detail.page_list.[N].dft_custom_header.[N].minimum
    object    -
  error.detail.page_list.[N].dft_custom_header.[N].mock.mock_id
    string    mock id
  error.detail.page_list.[N].dft_custom_header.[N].mock.mock_switch
    boolean    mock开关
  error.detail.page_list.[N].dft_custom_header.[N].mock.mock_url
    string    mock url
  error.detail.page_list.[N].dft_custom_header.[N].name
    string    参数名
  error.detail.page_list.[N].dft_custom_header.[N].pattern
    string    num和String有效
  error.detail.page_list.[N].dft_custom_header.[N].required
    boolean    是否必需参数
  error.detail.page_list.[N].dft_custom_header.[N].type
    string    参数类型
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.message
    string    消息
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.result
    string    结果
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].dft_custom_header.[N].validate_rule.x_example
    string    示例
  error.detail.page_list.[N].dft_custom_header.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].dft_custom_header.[N].xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].dft_retry_interval
    string    重试间隔时间 (ms) 为空表示不等待
  error.detail.page_list.[N].dft_retry_times
    string    重试次数
  error.detail.page_list.[N].dft_variable_list.[N].by_order
    integer    节点顺序
  error.detail.page_list.[N].dft_variable_list.[N].currentPermission
    string    当前人员权限
  error.detail.page_list.[N].dft_variable_list.[N].description
    string    参数描述
  error.detail.page_list.[N].dft_variable_list.[N].dynamicParam
    string    动态参数名称
  error.detail.page_list.[N].dft_variable_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  error.detail.page_list.[N].dft_variable_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  error.detail.page_list.[N].dft_variable_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].dft_variable_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].dft_variable_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  error.detail.page_list.[N].dft_variable_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  error.detail.page_list.[N].dft_variable_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  error.detail.page_list.[N].dft_variable_list.[N].name
    string    参数名称
  error.detail.page_list.[N].dft_variable_list.[N].node_id
    string    节点id
  error.detail.page_list.[N].dft_variable_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  error.detail.page_list.[N].dft_variable_list.[N].oldName
    string    旧名称
  error.detail.page_list.[N].dft_variable_list.[N].parent_node_id
    string    父节点id
  error.detail.page_list.[N].dft_variable_list.[N].property
    string    属性
  error.detail.page_list.[N].dft_variable_list.[N].regex
    string    内置函数枚举
  error.detail.page_list.[N].dft_variable_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  error.detail.page_list.[N].dft_variable_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  error.detail.page_list.[N].dft_variable_list.[N].type
    string    类型
  error.detail.page_list.[N].dft_variable_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  error.detail.page_list.[N].extra_info
    object    -
  error.detail.page_list.[N].group_name
    string    组名
  error.detail.page_list.[N].has_code
    integer    是否自带代码 0-不自带代码，该aw依赖source字段中的源；1-自带代码
  error.detail.page_list.[N].id
    string    id
  error.detail.page_list.[N].import_package.[N]
    array<string>    导入的包
  error.detail.page_list.[N].interface_label
    string    接口的x-extend
  error.detail.page_list.[N].is_favorite
    integer    是否是当前工程的收藏aw，该字段不存数据库，每次获取时实时判断
  error.detail.page_list.[N].is_folder
    string    判断是否为文件夹的标识
  error.detail.page_list.[N].keyword_variable_value.[N].by_order
    integer    节点顺序
  error.detail.page_list.[N].keyword_variable_value.[N].currentPermission
    string    当前人员权限
  error.detail.page_list.[N].keyword_variable_value.[N].description
    string    参数描述
  error.detail.page_list.[N].keyword_variable_value.[N].dynamicParam
    string    动态参数名称
  error.detail.page_list.[N].keyword_variable_value.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  error.detail.page_list.[N].keyword_variable_value.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  error.detail.page_list.[N].keyword_variable_value.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].keyword_variable_value.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].keyword_variable_value.[N].isSensitiveInfo
    boolean    是否是敏感字段
  error.detail.page_list.[N].keyword_variable_value.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  error.detail.page_list.[N].keyword_variable_value.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  error.detail.page_list.[N].keyword_variable_value.[N].name
    string    参数名称
  error.detail.page_list.[N].keyword_variable_value.[N].node_id
    string    节点id
  error.detail.page_list.[N].keyword_variable_value.[N].node_type
    integer    0/null-变量节点;1-目录节点
  error.detail.page_list.[N].keyword_variable_value.[N].oldName
    string    旧名称
  error.detail.page_list.[N].keyword_variable_value.[N].parent_node_id
    string    父节点id
  error.detail.page_list.[N].keyword_variable_value.[N].property
    string    属性
  error.detail.page_list.[N].keyword_variable_value.[N].regex
    string    内置函数枚举
  error.detail.page_list.[N].keyword_variable_value.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  error.detail.page_list.[N].keyword_variable_value.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  error.detail.page_list.[N].keyword_variable_value.[N].type
    string    类型
  error.detail.page_list.[N].keyword_variable_value.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  error.detail.page_list.[N].method
    string    方法
  error.detail.page_list.[N].name
    string    名称
  error.detail.page_list.[N].nameView
    string    aw在页面上显示的名字
  error.detail.page_list.[N].origin_project
    string    源工程信息，如果该aw是从其他工程过来的(继承或者copy to local)
  error.detail.page_list.[N].output_param_list.[N].by_order
    integer    节点顺序
  error.detail.page_list.[N].output_param_list.[N].currentPermission
    string    当前人员权限
  error.detail.page_list.[N].output_param_list.[N].description
    string    参数描述
  error.detail.page_list.[N].output_param_list.[N].dynamicParam
    string    动态参数名称
  error.detail.page_list.[N].output_param_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  error.detail.page_list.[N].output_param_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  error.detail.page_list.[N].output_param_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].output_param_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  error.detail.page_list.[N].output_param_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  error.detail.page_list.[N].output_param_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  error.detail.page_list.[N].output_param_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  error.detail.page_list.[N].output_param_list.[N].name
    string    参数名称
  error.detail.page_list.[N].output_param_list.[N].node_id
    string    节点id
  error.detail.page_list.[N].output_param_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  error.detail.page_list.[N].output_param_list.[N].oldName
    string    旧名称
  error.detail.page_list.[N].output_param_list.[N].parent_node_id
    string    父节点id
  error.detail.page_list.[N].output_param_list.[N].property
    string    属性
  error.detail.page_list.[N].output_param_list.[N].regex
    string    内置函数枚举
  error.detail.page_list.[N].output_param_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  error.detail.page_list.[N].output_param_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  error.detail.page_list.[N].output_param_list.[N].type
    string    类型
  error.detail.page_list.[N].output_param_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  error.detail.page_list.[N].page_no
    integer    当前页数
  error.detail.page_list.[N].page_size
    integer    每页条数
  error.detail.page_list.[N].param_type_and_dft_value.[N].basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].defaultValue
    string    默认值
  error.detail.page_list.[N].param_type_and_dft_value.[N].description
    string    aw参数描述
  error.detail.page_list.[N].param_type_and_dft_value.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  error.detail.page_list.[N].param_type_and_dft_value.[N].drop_down_value
    string    用于存储下拉菜单的值
  error.detail.page_list.[N].param_type_and_dft_value.[N].enum_type
    string    枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].format
    string    num和String有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  error.detail.page_list.[N].param_type_and_dft_value.[N].isChecked
    boolean    是否是被选中参数
  error.detail.page_list.[N].param_type_and_dft_value.[N].is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].param_type_and_dft_value.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  error.detail.page_list.[N].param_type_and_dft_value.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  error.detail.page_list.[N].param_type_and_dft_value.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.basic_value.value
    string    参数默认值，用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.defaultValue
    string    默认值
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.enum_type
    string    枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.enum_type_selected
    string    当前选中的枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.format
    string    num和String有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.is_big_field
    boolean    是否是大字段参数
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.maximum
    object    -
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.minLength
    integer    String类型最小长度
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.minimum
    object    -
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.pattern
    string    num和String有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.type
    string    参数类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.message
    string    消息
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.result
    string    结果
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.x_example
    string    示例
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].item.xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].param_type_and_dft_value.[N].maxItems
    integer    Array类型最大元素数
  error.detail.page_list.[N].param_type_and_dft_value.[N].maxLength
    integer    String类型最大长度
  error.detail.page_list.[N].param_type_and_dft_value.[N].maximum
    object    -
  error.detail.page_list.[N].param_type_and_dft_value.[N].minItems
    integer    Array类型最小元素数
  error.detail.page_list.[N].param_type_and_dft_value.[N].minLength
    integer    String类型最小长度
  error.detail.page_list.[N].param_type_and_dft_value.[N].minimum
    object    -
  error.detail.page_list.[N].param_type_and_dft_value.[N].mock.mock_id
    string    mock id
  error.detail.page_list.[N].param_type_and_dft_value.[N].mock.mock_switch
    boolean    mock开关
  error.detail.page_list.[N].param_type_and_dft_value.[N].mock.mock_url
    string    mock url
  error.detail.page_list.[N].param_type_and_dft_value.[N].name
    string    参数名
  error.detail.page_list.[N].param_type_and_dft_value.[N].pattern
    string    num和String有效
  error.detail.page_list.[N].param_type_and_dft_value.[N].required
    boolean    是否必需参数
  error.detail.page_list.[N].param_type_and_dft_value.[N].type
    string    参数类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.enabled
    boolean    是否启用的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.message
    string    消息
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.result
    string    结果
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.special_char
    string    特殊字符
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  error.detail.page_list.[N].param_type_and_dft_value.[N].validate_rule.x_example
    string    示例
  error.detail.page_list.[N].param_type_and_dft_value.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  error.detail.page_list.[N].param_type_and_dft_value.[N].xChoiceValue
    string    choice选择关系
  error.detail.page_list.[N].parent_id
    string    aw目录父编号
  error.detail.page_list.[N].project_id
    string    aw目录父编号
  error.detail.page_list.[N].protocol_type
    string    协议类型 (http/dsf/other)
  error.detail.page_list.[N].public_aw_lib.create_time
    string    创建时间
  error.detail.page_list.[N].public_aw_lib.create_time_stamp
    integer    创建时间戳
  error.detail.page_list.[N].public_aw_lib.create_time_string
    string    创建时间字符串
  error.detail.page_list.[N].public_aw_lib.create_user
    string    创建人
  error.detail.page_list.[N].public_aw_lib.document_link
    string    关联公共aw时的编辑链接
  error.detail.page_list.[N].public_aw_lib.id
    string    id
  error.detail.page_list.[N].public_aw_lib.name
    string    名称
  error.detail.page_list.[N].public_aw_lib.net_area.[N]
    array<string>    蓝区:Blue,绿区:Green,黄区:Yellow
  error.detail.page_list.[N].public_aw_lib.obs_temp_url
    string    obs临时url
  error.detail.page_list.[N].public_aw_lib.product_line
    string    产品线
  error.detail.page_list.[N].public_aw_lib.repo_branch
    string    仓库分支
  error.detail.page_list.[N].public_aw_lib.repo_lib_path
    string    存公共aw依赖jar包的目录
  error.detail.page_list.[N].public_aw_lib.repo_password
    string    仓库密码
  error.detail.page_list.[N].public_aw_lib.repo_private_key
    string    仓库秘钥
  error.detail.page_list.[N].public_aw_lib.repo_url
    string    仓库地址
  error.detail.page_list.[N].public_aw_lib.repo_username
    string    仓库用户名
  error.detail.page_list.[N].public_aw_lib.update_time
    string    更新时间
  error.detail.page_list.[N].public_aw_lib.update_time_stamp
    integer    更新时间戳
  error.detail.page_list.[N].public_aw_lib.update_time_string
    string    更新时间字符串
  error.detail.page_list.[N].public_aw_lib.update_user
    string    更新人
  error.detail.page_list.[N].public_aw_lib_id
    string    所属公共aw库Id
  error.detail.page_list.[N].region
    string    区域名称
  error.detail.page_list.[N].return_type
    string    返回类型
  error.detail.page_list.[N].root_id
    string    root id
  error.detail.page_list.[N].source
    string    来源
  error.detail.page_list.[N].special_type
    integer    特殊AW类型 0-common,10-header,1-beforeHeader
  error.detail.page_list.[N].tmssCaseNumber
    string    关键字管理的用例编号
  error.detail.page_list.[N].tmss_case_id
    string    关键字aw管理的用例ID
  error.detail.page_list.[N].total_page
    integer    总页数
  error.detail.page_list.[N].total_size
    integer    总条数
  error.detail.page_list.[N].update_time
    string    更新时间
  error.detail.page_list.[N].update_time_stamp
    integer    更新时间戳
  error.detail.page_list.[N].update_time_string
    string    更新字符串
  error.detail.page_list.[N].update_user
    string    更新人
  error.detail.page_list.[N].warningMsg
    string    警告信息
  error.detail.page_list.[N].yamlName
    string    所属yaml文件名称,该字段不存库，用来记录从哪个yaml文件导入
  error.detail.page_no
    integer    当前页数
  error.detail.page_size
    integer    每页条数
  error.detail.total_page
    integer    总页数
  error.detail.total_size
    integer    总条数
  error.reason
    string    错误原因
  reason
    string    失败原因
  result.page_list.[N].aw_code
    string    aw代码, hasCode为1时有效
  result.page_list.[N].aw_description
    string    模板描述
  result.page_list.[N].aw_ins_list.[N].alias_runaw
    string    AW内容描述字段
  result.page_list.[N].aw_ins_list.[N].authentication_info.access_key
    string    访问密钥
  result.page_list.[N].aw_ins_list.[N].authentication_info.secret_key
    string    私钥
  result.page_list.[N].aw_ins_list.[N].authentication_type
    string    认证类型,0-无认证;1-aksk认证
  result.page_list.[N].aw_ins_list.[N].aw_description
    string    脚本模板描述信息，在用例更新时添加
  result.page_list.[N].aw_ins_list.[N].aw_id
    string    aw id
  result.page_list.[N].aw_ins_list.[N].aw_type
    integer    aw类型 0-setup;1-test;2-teardown
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_code
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_description
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_mark
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_operationid
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_tags
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_type
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.aw_uniqueid
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.by_order
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.create_time
    string    创建时间
  result.page_list.[N].aw_ins_list.[N].basic_aw.create_time_stamp
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.create_time_string
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.create_user
    string    创建人
  result.page_list.[N].aw_ins_list.[N].basic_aw.create_user_id
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.delete_time
    string    更新时间
  result.page_list.[N].aw_ins_list.[N].basic_aw.delete_user
    string    删除人
  result.page_list.[N].aw_ins_list.[N].basic_aw.description
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.dft_check_point_list.[N]
    array<object>    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.dft_custom_header.[N]
    array<object>    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.dft_retry_interval
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.dft_retry_times
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.dft_variable_list.[N]
    array<object>    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.extra_info
    object    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.group_name
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.has_code
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.id
    string    id
  result.page_list.[N].aw_ins_list.[N].basic_aw.import_package.[N]
    array<string>    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.interface_label
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.is_favorite
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.method
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.name
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.nameView
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.origin_project
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.param_type_and_dft_value.[N]
    array<object>    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.project_id
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.protocol_type
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.public_aw_lib
    object    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.public_aw_lib_id
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.region
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.return_type
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.root_id
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.source
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.special_type
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.tmssCaseNumber
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.tmss_case_id
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.update_time
    string    更新时间
  result.page_list.[N].aw_ins_list.[N].basic_aw.update_time_stamp
    integer    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.update_time_string
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.update_user
    string    更新人
  result.page_list.[N].aw_ins_list.[N].basic_aw.warningMsg
    string    -
  result.page_list.[N].aw_ins_list.[N].basic_aw.yamlName
    string    -
  result.page_list.[N].aw_ins_list.[N].body_param_type
    string    instance的参数body体类型：form/text
  result.page_list.[N].aw_ins_list.[N].by_order
    integer    顺序
  result.page_list.[N].aw_ins_list.[N].changeSign
    integer    change sign
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].comparison
    string    运算符
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].description
    string    描述信息
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].property
    string    属性名称
  result.page_list.[N].aw_ins_list.[N].check_point_list.[N].value
    string    值
  result.page_list.[N].aw_ins_list.[N].condition_statement
    string    条件语句
  result.page_list.[N].aw_ins_list.[N].condition_type
    integer    条件类型 0-not condition;1-if begin;2-if
  result.page_list.[N].aw_ins_list.[N].create_time
    string    创建时间
  result.page_list.[N].aw_ins_list.[N].create_time_stamp
    integer    创建时间戳
  result.page_list.[N].aw_ins_list.[N].create_time_string
    string    创建时间字符串
  result.page_list.[N].aw_ins_list.[N].create_user
    string    创建人
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].defaultValue
    string    默认值
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].description
    string    aw参数描述
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].drop_down_value
    string    用于存储下拉菜单的值
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].enum_type
    string    枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].format
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].isChecked
    boolean    是否是被选中参数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.defaultValue
    string    默认值
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.enum_type
    string    枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.format
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maxItems
    integer    Array类型最大元素数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maxLength
    integer    String类型最大长度
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.maximum
    object    -
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minItems
    integer    Array类型最小元素数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minLength
    integer    String类型最小长度
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.minimum
    object    -
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.pattern
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.type
    string    参数类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.message
    string    消息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.result
    string    结果
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.special_char
    string    特殊字符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.validate_rule.x_example
    string    示例
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].item.xChoiceValue
    string    choice选择关系
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].maxItems
    integer    Array类型最大元素数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].maxLength
    integer    String类型最大长度
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].maximum
    object    -
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].minItems
    integer    Array类型最小元素数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].minLength
    integer    String类型最小长度
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].minimum
    object    -
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_id
    string    mock id
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_switch
    boolean    mock开关
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].mock.mock_url
    string    mock url
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].name
    string    参数名
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].pattern
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].required
    boolean    是否必需参数
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].type
    string    参数类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.message
    string    消息
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.result
    string    结果
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.special_char
    string    特殊字符
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].validate_rule.x_example
    string    示例
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].aw_ins_list.[N].custom_header.[N].xChoiceValue
    string    choice选择关系
  result.page_list.[N].aw_ins_list.[N].description
    string    描述
  result.page_list.[N].aw_ins_list.[N].error_info.error_content
    string    错误内容的描述
  result.page_list.[N].aw_ins_list.[N].error_info.error_index
    string    错误索引的描述
  result.page_list.[N].aw_ins_list.[N].error_info.error_point
    string    错误点的描述
  result.page_list.[N].aw_ins_list.[N].error_info.high_light
    boolean    是否高亮标识
  result.page_list.[N].aw_ins_list.[N].extra_info.childImportPackage.[N]
    array<string>    子级导入的包
  result.page_list.[N].aw_ins_list.[N].extra_info.document_link
    string    文档链接
  result.page_list.[N].aw_ins_list.[N].extra_info.http_method
    string    http请求方法
  result.page_list.[N].aw_ins_list.[N].extra_info.http_url
    string    HTTP请求的URL
  result.page_list.[N].aw_ins_list.[N].extra_info.importPackage.[N]
    array<string>    导入的包
  result.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_id
    string    mock id
  result.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_switch
    boolean    mock开关
  result.page_list.[N].aw_ins_list.[N].extra_info.mock.mock_url
    string    mock url
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].by_order
    integer    节点顺序
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].currentPermission
    string    当前人员权限
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].description
    string    参数描述
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].dynamicParam
    string    动态参数名称
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].isSensitiveInfo
    boolean    是否是敏感字段
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].name
    string    参数名称
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].node_id
    string    节点id
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].node_type
    integer    0/null-变量节点;1-目录节点
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].oldName
    string    旧名称
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].parent_node_id
    string    父节点id
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].property
    string    属性
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].regex
    string    内置函数枚举
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].type
    string    类型
  result.page_list.[N].aw_ins_list.[N].extra_info.outputParam.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  result.page_list.[N].aw_ins_list.[N].extra_info.param_dependent
    string    参数依赖
  result.page_list.[N].aw_ins_list.[N].extra_info.summary
    string    摘要
  result.page_list.[N].aw_ins_list.[N].from_outside
    integer    该aw是否来自外部工程 0-no;1-yes
  result.page_list.[N].aw_ins_list.[N].hasLevel
    integer    level
  result.page_list.[N].aw_ins_list.[N].header_array.[N]
    array<object>    -
  result.page_list.[N].aw_ins_list.[N].his_script
    string    值不为null表示老的IF判断语句；值为null表示新的IF判断语句
  result.page_list.[N].aw_ins_list.[N].id
    string    id
  result.page_list.[N].aw_ins_list.[N].is_basic
    integer    是否模板类型测试步骤 0：自定义URL配置类型；1：模板类型测试步骤
  result.page_list.[N].aw_ins_list.[N].is_contract_aw
    integer    是否是契约AW 0-否；1-yes
  result.page_list.[N].aw_ins_list.[N].is_disabled
    integer    是否被禁用 0-否；1-yes
  result.page_list.[N].aw_ins_list.[N].is_sectest_aw
    integer    是否是安全测试aw
  result.page_list.[N].aw_ins_list.[N].level
    integer    用例级别
  result.page_list.[N].aw_ins_list.[N].name
    string    名称
  result.page_list.[N].aw_ins_list.[N].param_dependent
    string    参数依赖规则
  result.page_list.[N].aw_ins_list.[N].param_dependent_enabled
    integer    是否启用参数依赖
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].defaultValue
    string    默认值
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].description
    string    aw参数描述
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].drop_down_value
    string    用于存储下拉菜单的值
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].enum_type
    string    枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].format
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].isChecked
    boolean    是否是被选中参数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.defaultValue
    string    默认值
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.enum_type
    string    枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.format
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maxItems
    integer    Array类型最大元素数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maxLength
    integer    String类型最大长度
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.maximum
    object    -
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minItems
    integer    Array类型最小元素数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minLength
    integer    String类型最小长度
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.minimum
    object    -
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.pattern
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.type
    string    参数类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.message
    string    消息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.result
    string    结果
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.special_char
    string    特殊字符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.validate_rule.x_example
    string    示例
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].item.xChoiceValue
    string    choice选择关系
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maxItems
    integer    Array类型最大元素数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maxLength
    integer    String类型最大长度
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].maximum
    object    -
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minItems
    integer    Array类型最小元素数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minLength
    integer    String类型最小长度
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].minimum
    object    -
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_id
    string    mock id
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_switch
    boolean    mock开关
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].mock.mock_url
    string    mock url
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].name
    string    参数名
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].pattern
    string    num和String有效
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].required
    boolean    是否必需参数
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].type
    string    参数类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.message
    string    消息
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.result
    string    结果
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.special_char
    string    特殊字符
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].validate_rule.x_example
    string    示例
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].aw_ins_list.[N].param_type_and_value.[N].xChoiceValue
    string    choice选择关系
  result.page_list.[N].aw_ins_list.[N].projectId
    string    awinstance所在的用例\逻辑用例\组合aw所属项目,该字段是新增字段,因此部分awinstance是无值的,所以只可写该值,而不能读取该值
  result.page_list.[N].aw_ins_list.[N].region
    string    区域名称
  result.page_list.[N].aw_ins_list.[N].relation
    string    awId层级关系
  result.page_list.[N].aw_ins_list.[N].relation_id
    string    relation id
  result.page_list.[N].aw_ins_list.[N].relation_type
    integer    映射类型 1-反向删除映射;2-用例自动添加的方向删除步骤
  result.page_list.[N].aw_ins_list.[N].retry_interval
    string    重试间隔时间 (ms) 为空表示不等待
  result.page_list.[N].aw_ins_list.[N].retry_times
    string    重试次数
  result.page_list.[N].aw_ins_list.[N].scriptName
    string    获取脚本生成时，要使用的步骤名称
  result.page_list.[N].aw_ins_list.[N].service_and_stage
    string    aw所来自工程的服务名和阶段名 fromOutside为1时该值有效
  result.page_list.[N].aw_ins_list.[N].special_type
    integer    测试步骤来源
  result.page_list.[N].aw_ins_list.[N].update_time
    string    更新时间
  result.page_list.[N].aw_ins_list.[N].update_time_stamp
    integer    更新时间戳
  result.page_list.[N].aw_ins_list.[N].update_time_string
    string    更新时间字符串
  result.page_list.[N].aw_ins_list.[N].update_user
    string    更新人
  result.page_list.[N].aw_ins_list.[N].user_id
    string    user id
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].by_order
    integer    节点顺序
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].currentPermission
    string    当前人员权限
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].description
    string    参数描述
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].dynamicParam
    string    动态参数名称
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].name
    string    参数名称
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].node_id
    string    节点id
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].oldName
    string    旧名称
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].parent_node_id
    string    父节点id
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].property
    string    属性
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].regex
    string    内置函数枚举
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].type
    string    类型
  result.page_list.[N].aw_ins_list.[N].variable_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  result.page_list.[N].aw_mark
    integer    aw标记 0-normal；1-new；2-update 3-delete
  result.page_list.[N].aw_operationid
    string    接口的operationId
  result.page_list.[N].aw_tags
    string    接口的tags
  result.page_list.[N].aw_type
    integer    AW类型1-普通aw,2-组合aw,3-导入aw
  result.page_list.[N].aw_uniqueid
    string    awOperationId_awTags的拼接
  result.page_list.[N].by_order
    integer    顺序
  result.page_list.[N].cata_type
    integer    目录层级
  result.page_list.[N].create_time
    string    创建时间
  result.page_list.[N].create_time_stamp
    integer    时间戳字段
  result.page_list.[N].create_time_string
    string    时间字符串
  result.page_list.[N].create_user
    string    创建人
  result.page_list.[N].create_user_id
    string    创建人id
  result.page_list.[N].custom_aw_libs.[N].awInsId
    string    所属的AWInstance的ID
  result.page_list.[N].custom_aw_libs.[N].create_time
    string    创建时间
  result.page_list.[N].custom_aw_libs.[N].create_time_stamp
    integer    创建时间戳
  result.page_list.[N].custom_aw_libs.[N].create_time_string
    string    创建时间字符串
  result.page_list.[N].custom_aw_libs.[N].create_user
    string    创建人
  result.page_list.[N].custom_aw_libs.[N].current_size
    integer    当前大小
  result.page_list.[N].custom_aw_libs.[N].filePath
    string    文件路径
  result.page_list.[N].custom_aw_libs.[N].id
    string    id
  result.page_list.[N].custom_aw_libs.[N].name
    string    文件在系统中的名字
  result.page_list.[N].custom_aw_libs.[N].originName
    string    文件的原名
  result.page_list.[N].custom_aw_libs.[N].projectId
    string    项目ID
  result.page_list.[N].custom_aw_libs.[N].region
    string    区域名称
  result.page_list.[N].custom_aw_libs.[N].testcase_id
    string    测试用例的唯一标识符
  result.page_list.[N].custom_aw_libs.[N].update_time
    string    更新时间
  result.page_list.[N].custom_aw_libs.[N].update_time_stamp
    integer    更新时间戳
  result.page_list.[N].custom_aw_libs.[N].update_time_string
    string    更新时间字符串
  result.page_list.[N].custom_aw_libs.[N].update_user
    string    更新人
  result.page_list.[N].delete_time
    string    更新时间
  result.page_list.[N].delete_user
    string    删除人
  result.page_list.[N].description
    string    描述
  result.page_list.[N].dft_check_point_list.[N].comparison
    string    运算符
  result.page_list.[N].dft_check_point_list.[N].description
    string    描述信息
  result.page_list.[N].dft_check_point_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].dft_check_point_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].dft_check_point_list.[N].property
    string    属性名称
  result.page_list.[N].dft_check_point_list.[N].value
    string    值
  result.page_list.[N].dft_custom_header.[N].basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].dft_custom_header.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].dft_custom_header.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  result.page_list.[N].dft_custom_header.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].dft_custom_header.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  result.page_list.[N].dft_custom_header.[N].defaultValue
    string    默认值
  result.page_list.[N].dft_custom_header.[N].description
    string    aw参数描述
  result.page_list.[N].dft_custom_header.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  result.page_list.[N].dft_custom_header.[N].drop_down_value
    string    用于存储下拉菜单的值
  result.page_list.[N].dft_custom_header.[N].enum_type
    string    枚举类型
  result.page_list.[N].dft_custom_header.[N].enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].dft_custom_header.[N].format
    string    num和String有效
  result.page_list.[N].dft_custom_header.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  result.page_list.[N].dft_custom_header.[N].isChecked
    boolean    是否是被选中参数
  result.page_list.[N].dft_custom_header.[N].is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].dft_custom_header.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  result.page_list.[N].dft_custom_header.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  result.page_list.[N].dft_custom_header.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  result.page_list.[N].dft_custom_header.[N].item.basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].dft_custom_header.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].dft_custom_header.[N].item.defaultValue
    string    默认值
  result.page_list.[N].dft_custom_header.[N].item.enum_type
    string    枚举类型
  result.page_list.[N].dft_custom_header.[N].item.enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].dft_custom_header.[N].item.format
    string    num和String有效
  result.page_list.[N].dft_custom_header.[N].item.is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].dft_custom_header.[N].item.maxItems
    integer    Array类型最大元素数
  result.page_list.[N].dft_custom_header.[N].item.maxLength
    integer    String类型最大长度
  result.page_list.[N].dft_custom_header.[N].item.maximum
    object    -
  result.page_list.[N].dft_custom_header.[N].item.minItems
    integer    Array类型最小元素数
  result.page_list.[N].dft_custom_header.[N].item.minLength
    integer    String类型最小长度
  result.page_list.[N].dft_custom_header.[N].item.minimum
    object    -
  result.page_list.[N].dft_custom_header.[N].item.pattern
    string    num和String有效
  result.page_list.[N].dft_custom_header.[N].item.type
    string    参数类型
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.message
    string    消息
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.result
    string    结果
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.special_char
    string    特殊字符
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].dft_custom_header.[N].item.validate_rule.x_example
    string    示例
  result.page_list.[N].dft_custom_header.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].dft_custom_header.[N].item.xChoiceValue
    string    choice选择关系
  result.page_list.[N].dft_custom_header.[N].maxItems
    integer    Array类型最大元素数
  result.page_list.[N].dft_custom_header.[N].maxLength
    integer    String类型最大长度
  result.page_list.[N].dft_custom_header.[N].maximum
    object    -
  result.page_list.[N].dft_custom_header.[N].minItems
    integer    Array类型最小元素数
  result.page_list.[N].dft_custom_header.[N].minLength
    integer    String类型最小长度
  result.page_list.[N].dft_custom_header.[N].minimum
    object    -
  result.page_list.[N].dft_custom_header.[N].mock.mock_id
    string    mock id
  result.page_list.[N].dft_custom_header.[N].mock.mock_switch
    boolean    mock开关
  result.page_list.[N].dft_custom_header.[N].mock.mock_url
    string    mock url
  result.page_list.[N].dft_custom_header.[N].name
    string    参数名
  result.page_list.[N].dft_custom_header.[N].pattern
    string    num和String有效
  result.page_list.[N].dft_custom_header.[N].required
    boolean    是否必需参数
  result.page_list.[N].dft_custom_header.[N].type
    string    参数类型
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].dft_custom_header.[N].validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].dft_custom_header.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].dft_custom_header.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].dft_custom_header.[N].validate_rule.message
    string    消息
  result.page_list.[N].dft_custom_header.[N].validate_rule.result
    string    结果
  result.page_list.[N].dft_custom_header.[N].validate_rule.special_char
    string    特殊字符
  result.page_list.[N].dft_custom_header.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].dft_custom_header.[N].validate_rule.x_example
    string    示例
  result.page_list.[N].dft_custom_header.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].dft_custom_header.[N].xChoiceValue
    string    choice选择关系
  result.page_list.[N].dft_retry_interval
    string    重试间隔时间 (ms) 为空表示不等待
  result.page_list.[N].dft_retry_times
    string    重试次数
  result.page_list.[N].dft_variable_list.[N].by_order
    integer    节点顺序
  result.page_list.[N].dft_variable_list.[N].currentPermission
    string    当前人员权限
  result.page_list.[N].dft_variable_list.[N].description
    string    参数描述
  result.page_list.[N].dft_variable_list.[N].dynamicParam
    string    动态参数名称
  result.page_list.[N].dft_variable_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  result.page_list.[N].dft_variable_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  result.page_list.[N].dft_variable_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].dft_variable_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].dft_variable_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  result.page_list.[N].dft_variable_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  result.page_list.[N].dft_variable_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  result.page_list.[N].dft_variable_list.[N].name
    string    参数名称
  result.page_list.[N].dft_variable_list.[N].node_id
    string    节点id
  result.page_list.[N].dft_variable_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  result.page_list.[N].dft_variable_list.[N].oldName
    string    旧名称
  result.page_list.[N].dft_variable_list.[N].parent_node_id
    string    父节点id
  result.page_list.[N].dft_variable_list.[N].property
    string    属性
  result.page_list.[N].dft_variable_list.[N].regex
    string    内置函数枚举
  result.page_list.[N].dft_variable_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  result.page_list.[N].dft_variable_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  result.page_list.[N].dft_variable_list.[N].type
    string    类型
  result.page_list.[N].dft_variable_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  result.page_list.[N].extra_info
    object    -
  result.page_list.[N].group_name
    string    组名
  result.page_list.[N].has_code
    integer    是否自带代码 0-不自带代码，该aw依赖source字段中的源；1-自带代码
  result.page_list.[N].id
    string    id
  result.page_list.[N].import_package.[N]
    array<string>    导入的包
  result.page_list.[N].interface_label
    string    接口的x-extend
  result.page_list.[N].is_favorite
    integer    是否是当前工程的收藏aw，该字段不存数据库，每次获取时实时判断
  result.page_list.[N].is_folder
    string    判断是否为文件夹的标识
  result.page_list.[N].keyword_variable_value.[N].by_order
    integer    节点顺序
  result.page_list.[N].keyword_variable_value.[N].currentPermission
    string    当前人员权限
  result.page_list.[N].keyword_variable_value.[N].description
    string    参数描述
  result.page_list.[N].keyword_variable_value.[N].dynamicParam
    string    动态参数名称
  result.page_list.[N].keyword_variable_value.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  result.page_list.[N].keyword_variable_value.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  result.page_list.[N].keyword_variable_value.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].keyword_variable_value.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].keyword_variable_value.[N].isSensitiveInfo
    boolean    是否是敏感字段
  result.page_list.[N].keyword_variable_value.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  result.page_list.[N].keyword_variable_value.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  result.page_list.[N].keyword_variable_value.[N].name
    string    参数名称
  result.page_list.[N].keyword_variable_value.[N].node_id
    string    节点id
  result.page_list.[N].keyword_variable_value.[N].node_type
    integer    0/null-变量节点;1-目录节点
  result.page_list.[N].keyword_variable_value.[N].oldName
    string    旧名称
  result.page_list.[N].keyword_variable_value.[N].parent_node_id
    string    父节点id
  result.page_list.[N].keyword_variable_value.[N].property
    string    属性
  result.page_list.[N].keyword_variable_value.[N].regex
    string    内置函数枚举
  result.page_list.[N].keyword_variable_value.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  result.page_list.[N].keyword_variable_value.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  result.page_list.[N].keyword_variable_value.[N].type
    string    类型
  result.page_list.[N].keyword_variable_value.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  result.page_list.[N].method
    string    方法
  result.page_list.[N].name
    string    名称
  result.page_list.[N].nameView
    string    aw在页面上显示的名字
  result.page_list.[N].origin_project
    string    源工程信息，如果该aw是从其他工程过来的(继承或者copy to local)
  result.page_list.[N].output_param_list.[N].by_order
    integer    节点顺序
  result.page_list.[N].output_param_list.[N].currentPermission
    string    当前人员权限
  result.page_list.[N].output_param_list.[N].description
    string    参数描述
  result.page_list.[N].output_param_list.[N].dynamicParam
    string    动态参数名称
  result.page_list.[N].output_param_list.[N].dynamicParamFlag
    boolean    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  result.page_list.[N].output_param_list.[N].functionParams
    string    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  result.page_list.[N].output_param_list.[N].function_arg
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].output_param_list.[N].function_type
    string    响应提取时要使用什么方法处理参数
  result.page_list.[N].output_param_list.[N].isSensitiveInfo
    boolean    是否是敏感字段
  result.page_list.[N].output_param_list.[N].isSensitiveModified
    boolean    敏感字段是否被修改，不敏感字段不关注此值
  result.page_list.[N].output_param_list.[N].is_out_put
    boolean    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  result.page_list.[N].output_param_list.[N].name
    string    参数名称
  result.page_list.[N].output_param_list.[N].node_id
    string    节点id
  result.page_list.[N].output_param_list.[N].node_type
    integer    0/null-变量节点;1-目录节点
  result.page_list.[N].output_param_list.[N].oldName
    string    旧名称
  result.page_list.[N].output_param_list.[N].parent_node_id
    string    父节点id
  result.page_list.[N].output_param_list.[N].property
    string    属性
  result.page_list.[N].output_param_list.[N].regex
    string    内置函数枚举
  result.page_list.[N].output_param_list.[N].sensitiveInfoSetterTime
    string    敏感参数设置时间
  result.page_list.[N].output_param_list.[N].sensitiveInfoSetterUser
    string    敏感参数设置者名称
  result.page_list.[N].output_param_list.[N].type
    string    类型
  result.page_list.[N].output_param_list.[N].variableType
    integer    变量类型（0：text，10-16：7个内置函数）
  result.page_list.[N].page_no
    integer    当前页数
  result.page_list.[N].page_size
    integer    每页条数
  result.page_list.[N].param_type_and_dft_value.[N].basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].param_type_and_dft_value.[N].basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].param_type_and_dft_value.[N].basic_value_list.[N].value
    string    参数默认值，用例有效
  result.page_list.[N].param_type_and_dft_value.[N].basic_value_list.[N].value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].param_type_and_dft_value.[N].custom_body
    string    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  result.page_list.[N].param_type_and_dft_value.[N].defaultValue
    string    默认值
  result.page_list.[N].param_type_and_dft_value.[N].description
    string    aw参数描述
  result.page_list.[N].param_type_and_dft_value.[N].disabled
    boolean    是否禁用 只有非必需参数才能被禁用
  result.page_list.[N].param_type_and_dft_value.[N].drop_down_value
    string    用于存储下拉菜单的值
  result.page_list.[N].param_type_and_dft_value.[N].enum_type
    string    枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].format
    string    num和String有效
  result.page_list.[N].param_type_and_dft_value.[N].in_type
    integer    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  result.page_list.[N].param_type_and_dft_value.[N].isChecked
    boolean    是否是被选中参数
  result.page_list.[N].param_type_and_dft_value.[N].is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].param_type_and_dft_value.[N].is_body_custom
    integer    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  result.page_list.[N].param_type_and_dft_value.[N].is_contract_param
    integer    是否是契约AW 0-否；1-yes
  result.page_list.[N].param_type_and_dft_value.[N].is_sensitive
    boolean    是否敏感参数，0  是，  1 不是
  result.page_list.[N].param_type_and_dft_value.[N].item.basic_value.value
    string    参数默认值，用例有效
  result.page_list.[N].param_type_and_dft_value.[N].item.basic_value.value_range
    string    参数值范围，逻辑用例有效
  result.page_list.[N].param_type_and_dft_value.[N].item.defaultValue
    string    默认值
  result.page_list.[N].param_type_and_dft_value.[N].item.enum_type
    string    枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].item.enum_type_selected
    string    当前选中的枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].item.format
    string    num和String有效
  result.page_list.[N].param_type_and_dft_value.[N].item.is_big_field
    boolean    是否是大字段参数
  result.page_list.[N].param_type_and_dft_value.[N].item.maxItems
    integer    Array类型最大元素数
  result.page_list.[N].param_type_and_dft_value.[N].item.maxLength
    integer    String类型最大长度
  result.page_list.[N].param_type_and_dft_value.[N].item.maximum
    object    -
  result.page_list.[N].param_type_and_dft_value.[N].item.minItems
    integer    Array类型最小元素数
  result.page_list.[N].param_type_and_dft_value.[N].item.minLength
    integer    String类型最小长度
  result.page_list.[N].param_type_and_dft_value.[N].item.minimum
    object    -
  result.page_list.[N].param_type_and_dft_value.[N].item.pattern
    string    num和String有效
  result.page_list.[N].param_type_and_dft_value.[N].item.type
    string    参数类型
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.message
    string    消息
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.result
    string    结果
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.special_char
    string    特殊字符
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].param_type_and_dft_value.[N].item.validate_rule.x_example
    string    示例
  result.page_list.[N].param_type_and_dft_value.[N].item.value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].item.xChoiceValue
    string    choice选择关系
  result.page_list.[N].param_type_and_dft_value.[N].maxItems
    integer    Array类型最大元素数
  result.page_list.[N].param_type_and_dft_value.[N].maxLength
    integer    String类型最大长度
  result.page_list.[N].param_type_and_dft_value.[N].maximum
    object    -
  result.page_list.[N].param_type_and_dft_value.[N].minItems
    integer    Array类型最小元素数
  result.page_list.[N].param_type_and_dft_value.[N].minLength
    integer    String类型最小长度
  result.page_list.[N].param_type_and_dft_value.[N].minimum
    object    -
  result.page_list.[N].param_type_and_dft_value.[N].mock.mock_id
    string    mock id
  result.page_list.[N].param_type_and_dft_value.[N].mock.mock_switch
    boolean    mock开关
  result.page_list.[N].param_type_and_dft_value.[N].mock.mock_url
    string    mock url
  result.page_list.[N].param_type_and_dft_value.[N].name
    string    参数名
  result.page_list.[N].param_type_and_dft_value.[N].pattern
    string    num和String有效
  result.page_list.[N].param_type_and_dft_value.[N].required
    boolean    是否必需参数
  result.page_list.[N].param_type_and_dft_value.[N].type
    string    参数类型
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    integer    条件索引，用于标识当前处理的是哪个条件
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    array<string>    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    string    比较值
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    string    比较
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    boolean    条件
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    array<string>    无效值列表
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    string    名称
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    string    空值信息
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    string    关系映射，key为整数，value为字符串
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    integer    关系数量
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    array<string>    值列表
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    integer    声明索引，用于标识当前处理的是哪个声明
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.enabled
    boolean    是否启用的标识符
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.is_configDep
    boolean    配置依赖的标识符
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.is_dependent
    boolean    是否依赖的标识符
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.message
    string    消息
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.result
    string    结果
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.special_char
    string    特殊字符
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.special_char_valid
    string    特殊字符的有效性
  result.page_list.[N].param_type_and_dft_value.[N].validate_rule.x_example
    string    示例
  result.page_list.[N].param_type_and_dft_value.[N].value_type
    integer    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  result.page_list.[N].param_type_and_dft_value.[N].xChoiceValue
    string    choice选择关系
  result.page_list.[N].parent_id
    string    aw目录父编号
  result.page_list.[N].project_id
    string    aw目录父编号
  result.page_list.[N].protocol_type
    string    协议类型 (http/dsf/other)
  result.page_list.[N].public_aw_lib.create_time
    string    创建时间
  result.page_list.[N].public_aw_lib.create_time_stamp
    integer    创建时间戳
  result.page_list.[N].public_aw_lib.create_time_string
    string    创建时间字符串
  result.page_list.[N].public_aw_lib.create_user
    string    创建人
  result.page_list.[N].public_aw_lib.document_link
    string    关联公共aw时的编辑链接
  result.page_list.[N].public_aw_lib.id
    string    id
  result.page_list.[N].public_aw_lib.name
    string    名称
  result.page_list.[N].public_aw_lib.net_area.[N]
    array<string>    蓝区:Blue,绿区:Green,黄区:Yellow
  result.page_list.[N].public_aw_lib.obs_temp_url
    string    obs临时url
  result.page_list.[N].public_aw_lib.product_line
    string    产品线
  result.page_list.[N].public_aw_lib.repo_branch
    string    仓库分支
  result.page_list.[N].public_aw_lib.repo_lib_path
    string    存公共aw依赖jar包的目录
  result.page_list.[N].public_aw_lib.repo_password
    string    仓库密码
  result.page_list.[N].public_aw_lib.repo_private_key
    string    仓库秘钥
  result.page_list.[N].public_aw_lib.repo_url
    string    仓库地址
  result.page_list.[N].public_aw_lib.repo_username
    string    仓库用户名
  result.page_list.[N].public_aw_lib.update_time
    string    更新时间
  result.page_list.[N].public_aw_lib.update_time_stamp
    integer    更新时间戳
  result.page_list.[N].public_aw_lib.update_time_string
    string    更新时间字符串
  result.page_list.[N].public_aw_lib.update_user
    string    更新人
  result.page_list.[N].public_aw_lib_id
    string    所属公共aw库Id
  result.page_list.[N].region
    string    区域名称
  result.page_list.[N].return_type
    string    返回类型
  result.page_list.[N].root_id
    string    root id
  result.page_list.[N].source
    string    来源
  result.page_list.[N].special_type
    integer    特殊AW类型 0-common,10-header,1-beforeHeader
  result.page_list.[N].tmssCaseNumber
    string    关键字管理的用例编号
  result.page_list.[N].tmss_case_id
    string    关键字aw管理的用例ID
  result.page_list.[N].total_page
    integer    总页数
  result.page_list.[N].total_size
    integer    总条数
  result.page_list.[N].update_time
    string    更新时间
  result.page_list.[N].update_time_stamp
    integer    更新时间戳
  result.page_list.[N].update_time_string
    string    更新字符串
  result.page_list.[N].update_user
    string    更新人
  result.page_list.[N].warningMsg
    string    警告信息
  result.page_list.[N].yamlName
    string    所属yaml文件名称,该字段不存库，用来记录从哪个yaml文件导入
  result.page_no
    integer    当前页数
  result.page_size
    integer    每页条数
  result.total_page
    integer    总页数
  result.total_size
    integer    总条数
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"page_no\": 1,\n        \"page_size\": 10,\n        \"total_page\": 1,\n        \"total_size\": 1,\n        \"page_list\": [\n            {\n                \"id\": \"dfaba6a51f024c1f95229c1059ca34e0\",\n                \"warningMsg\": null,\n                \"source\": \"\",\n                \"method\": \"\",\n                \"description\": null,\n                \"nameView\": null,\n                \"tmssCaseNumber\": null,\n                \"region\": null,\n                \"yamlName\": null,\n                \"create_time_string\": \"2024-04-11 19:48:13 GMT+08:00\",\n                \"update_time_string\": \"2024-04-11 19:48:13 GMT+08:00\",\n                \"create_time_stamp\": 1712836093000,\n                \"update_time_stamp\": 1712836093000,\n                \"create_user\": \"devcloud_devcloud_s00314720_01\",\n                \"create_time\": \"2024-04-11T07:48:13+0800\",\n                \"update_user\": \"devcloud_devcloud_s00314720_01\",\n                \"update_time\": \"2024-04-11T07:48:13+0800\",\n                \"name\": \"默认文件夹\",\n                \"param_type_and_dft_value\": null,\n                \"dft_custom_header\": null,\n                \"dft_check_point_list\": null,\n                \"dft_variable_list\": null,\n                \"keyword_variable_value\": null,\n                \"dft_retry_times\": \"\",\n                \"dft_retry_interval\": \"\",\n                \"return_type\": \"\",\n                \"aw_type\": 0,\n                \"aw_ins_list\": null,\n                \"project_id\": \"09645c1f3f954a8d9ab29174857cffc5\",\n                \"public_aw_lib_id\": \"\",\n                \"special_type\": null,\n                \"has_code\": null,\n                \"aw_code\": \"\",\n                \"group_name\": \"\",\n                \"protocol_type\": \"\",\n                \"by_order\": null,\n                \"aw_mark\": null,\n                \"output_param_list\": null,\n                \"is_favorite\": null,\n                \"tmss_case_id\": null,\n                \"create_user_id\": \"\",\n                \"aw_description\": null,\n                \"origin_project\": null,\n                \"aw_uniqueid\": null,\n                \"aw_tags\": null,\n                \"aw_operationid\": null,\n                \"interface_label\": null,\n                \"import_package\": null,\n                \"public_aw_lib\": null,\n                \"root_id\": null,\n                \"custom_aw_libs\": null,\n                \"delete_time\": null,\n                \"delete_user\": null,\n                \"parent_id\": \"TOP\",\n                \"is_folder\": \"0\",\n                \"cata_type\": 4,\n                \"page_no\": null,\n                \"page_size\": null,\n                \"total_page\": null,\n                \"total_size\": null,\n                \"child_list\": [],\n                \"extra_info\": null\n            }\n        ]\n    },\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
