# UpdateTestCaseAndScript

更新tmss用例和用例脚本

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v4/{{project_id}}/testcase/{{tmss_case_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tmss_case_uri
    required    string    path    TMSS用例uri
  --turn_on_awmapping
    optional    boolean    query    新组合AW开关
  --activity_id
    optional    string    body    活动id
  --addToPlan
    optional    boolean    body    是否添加到计划
  --aw_cata_list.[N].aw_dir
    optional    string    body    aw归属目录信息
  --aw_cata_list.[N].cata_type
    optional    integer    body    目录层级
  --aw_cata_list.[N].create_time
    optional    string    body    创建时间
  --aw_cata_list.[N].create_user
    optional    string    body    创建人
  --aw_cata_list.[N].create_user_id
    optional    string    body    创建人id
  --aw_cata_list.[N].desc
    optional    string    body    目录描述
  --aw_cata_list.[N].extra_info
    optional    string    body    引用次数
  --aw_cata_list.[N].id
    optional    string    body    id
  --aw_cata_list.[N].is_folder
    optional    string    body    判断是否为文件夹的标识
  --aw_cata_list.[N].name
    optional    string    body    名称
  --aw_cata_list.[N].nameView
    optional    string    body    aw在页面上显示的名字
  --aw_cata_list.[N].parent_id
    optional    string    body    aw目录父编号
  --aw_cata_list.[N].project_id
    optional    string    body    工程ID
  --aw_cata_list.[N].refCnt
    optional    integer    body    引用次数
  --aw_cata_list.[N].region
    optional    string    body    区域名称
  --aw_cata_list.[N].update_time
    optional    string    body    更新时间
  --aw_cata_list.[N].update_user
    optional    string    body    更新人
  --aw_instance.setup_aw_list.[N].alias_runaw
    optional    string    body    AW内容描述字段
  --aw_instance.setup_aw_list.[N].authentication_info.access_key
    optional    string    body    访问密钥
  --aw_instance.setup_aw_list.[N].authentication_info.secret_key
    optional    string    body    私钥
  --aw_instance.setup_aw_list.[N].authentication_type
    optional    string    body    认证类型,0-无认证;1-aksk认证
  --aw_instance.setup_aw_list.[N].aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.setup_aw_list.[N].aw_id
    optional    string    body    aw id
  --aw_instance.setup_aw_list.[N].aw_type
    optional    integer    body    aw类型 0-setup;1-test;2-teardown
  --aw_instance.setup_aw_list.[N].basic_aw.aw_code
    optional    string    body    aw代码, hasCode为1时有效
  --aw_instance.setup_aw_list.[N].basic_aw.aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.setup_aw_list.[N].basic_aw.aw_mark
    optional    integer    body    aw标记 0-normal；1-new；2-update 3-delete
  --aw_instance.setup_aw_list.[N].basic_aw.aw_operationid
    optional    string    body    接口的operationId
  --aw_instance.setup_aw_list.[N].basic_aw.aw_tags
    optional    string    body    接口的tags
  --aw_instance.setup_aw_list.[N].basic_aw.aw_type
    optional    integer    body    AW类型1-普通aw,2-组合aw,3-导入aw
  --aw_instance.setup_aw_list.[N].basic_aw.aw_uniqueid
    optional    string    body    awOperationId_awTags的拼接
  --aw_instance.setup_aw_list.[N].basic_aw.by_order
    optional    integer    body    顺序
  --aw_instance.setup_aw_list.[N].basic_aw.create_time
    optional    string    body    创建时间
  --aw_instance.setup_aw_list.[N].basic_aw.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.create_user
    optional    string    body    创建人
  --aw_instance.setup_aw_list.[N].basic_aw.create_user_id
    optional    string    body    创建人id
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].awInsId
    optional    string    body    所属的AWInstance的ID
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time
    optional    string    body    创建时间
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].create_user
    optional    string    body    创建人
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].current_size
    optional    integer    body    当前大小
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].filePath
    optional    string    body    文件路径
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].id
    optional    string    body    id
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].originName
    optional    string    body    文件的原名
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].projectId
    optional    string    body    项目ID
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].region
    optional    string    body    区域名称
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].testcase_id
    optional    string    body    测试用例的唯一标识符
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time
    optional    string    body    更新时间
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.custom_aw_libs.[N].update_user
    optional    string    body    更新人
  --aw_instance.setup_aw_list.[N].basic_aw.delete_time
    optional    string    body    删除时间
  --aw_instance.setup_aw_list.[N].basic_aw.delete_user
    optional    string    body    删除人
  --aw_instance.setup_aw_list.[N].basic_aw.description
    optional    string    body    描述
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_check_point_list.[N].value
    optional    string    body    值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].basic_aw.dft_retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.setup_aw_list.[N].basic_aw.dft_retry_times
    optional    string    body    重试次数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].property
    optional    string    body    属性
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].type
    optional    string    body    类型
  --aw_instance.setup_aw_list.[N].basic_aw.dft_variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.setup_aw_list.[N].basic_aw.extra_info
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.group_name
    optional    string    body    组名
  --aw_instance.setup_aw_list.[N].basic_aw.has_code
    optional    integer    body    是否自带代码 0-不自带代码，该aw依赖source字段中的源；1-自带代码
  --aw_instance.setup_aw_list.[N].basic_aw.id
    optional    string    body    id
  --aw_instance.setup_aw_list.[N].basic_aw.import_package.[N]
    optional    array<string>    body    导入的包
  --aw_instance.setup_aw_list.[N].basic_aw.interface_label
    optional    string    body    接口的x-extend
  --aw_instance.setup_aw_list.[N].basic_aw.is_favorite
    optional    integer    body    是否是当前工程的收藏aw，该字段不存数据库，每次获取时实时判断
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].description
    optional    string    body    参数描述
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].name
    optional    string    body    参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].node_id
    optional    string    body    节点id
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].oldName
    optional    string    body    旧名称
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].property
    optional    string    body    属性
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].type
    optional    string    body    类型
  --aw_instance.setup_aw_list.[N].basic_aw.keyword_variable_value.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.setup_aw_list.[N].basic_aw.method
    optional    string    body    方法
  --aw_instance.setup_aw_list.[N].basic_aw.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.nameView
    optional    string    body    aw在页面上显示的名字
  --aw_instance.setup_aw_list.[N].basic_aw.origin_project
    optional    string    body    源工程信息，如果该aw是从其他工程过来的(继承或者copy to local)
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].description
    optional    string    body    参数描述
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].name
    optional    string    body    参数名称
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].property
    optional    string    body    属性
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].type
    optional    string    body    类型
  --aw_instance.setup_aw_list.[N].basic_aw.output_param_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].name
    optional    string    body    参数名
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].basic_aw.param_type_and_dft_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].basic_aw.project_id
    optional    string    body    工程ID
  --aw_instance.setup_aw_list.[N].basic_aw.protocol_type
    optional    string    body    协议类型 (http/dsf/other)
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.create_time
    optional    string    body    创建时间
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.create_user
    optional    string    body    创建人
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.document_link
    optional    string    body    文档链接
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.id
    optional    string    body    id
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.net_area.[N]
    optional    array<string>    body    蓝区:Blue,绿区:Green,黄区:Yellow
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.obs_temp_url
    optional    string    body    obs临时url
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.product_line
    optional    string    body    产品线
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_branch
    optional    string    body    仓库分支
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_lib_path
    optional    string    body    存公共aw依赖jar包的目录
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_password
    optional    string    body    仓库密码
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_private_key
    optional    string    body    仓库秘钥
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_url
    optional    string    body    仓库地址
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.repo_username
    optional    string    body    仓库用户名
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.update_time
    optional    string    body    更新时间
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib.update_user
    optional    string    body    更新人
  --aw_instance.setup_aw_list.[N].basic_aw.public_aw_lib_id
    optional    string    body    所属公共aw库Id
  --aw_instance.setup_aw_list.[N].basic_aw.region
    optional    string    body    区域名称
  --aw_instance.setup_aw_list.[N].basic_aw.return_type
    optional    string    body    返回类型
  --aw_instance.setup_aw_list.[N].basic_aw.root_id
    optional    string    body    root id
  --aw_instance.setup_aw_list.[N].basic_aw.source
    optional    string    body    来源
  --aw_instance.setup_aw_list.[N].basic_aw.special_type
    optional    integer    body    测试步骤来源
  --aw_instance.setup_aw_list.[N].basic_aw.tmssCaseNumber
    optional    string    body    关键字管理的用例编号
  --aw_instance.setup_aw_list.[N].basic_aw.tmss_case_id
    optional    string    body    关键字aw管理的用例ID
  --aw_instance.setup_aw_list.[N].basic_aw.update_time
    optional    string    body    更新时间
  --aw_instance.setup_aw_list.[N].basic_aw.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.setup_aw_list.[N].basic_aw.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.setup_aw_list.[N].basic_aw.update_user
    optional    string    body    更新人
  --aw_instance.setup_aw_list.[N].basic_aw.warningMsg
    optional    string    body    警告信息
  --aw_instance.setup_aw_list.[N].basic_aw.yamlName
    optional    string    body    所属yaml文件名称,该字段不存库，用来记录从哪个yaml文件导入
  --aw_instance.setup_aw_list.[N].body_param_type
    optional    string    body    instance的参数body体类型：form/text
  --aw_instance.setup_aw_list.[N].by_order
    optional    integer    body    顺序
  --aw_instance.setup_aw_list.[N].changeSign
    optional    integer    body    change sign
  --aw_instance.setup_aw_list.[N].check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.setup_aw_list.[N].check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.setup_aw_list.[N].check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.setup_aw_list.[N].check_point_list.[N].value
    optional    string    body    值
  --aw_instance.setup_aw_list.[N].condition_statement
    optional    string    body    条件语句
  --aw_instance.setup_aw_list.[N].condition_type
    optional    integer    body    条件类型 0-not condition;1-if begin;2-if
  --aw_instance.setup_aw_list.[N].create_time
    optional    string    body    创建时间
  --aw_instance.setup_aw_list.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.setup_aw_list.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.setup_aw_list.[N].create_user
    optional    string    body    创建人
  --aw_instance.setup_aw_list.[N].custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.setup_aw_list.[N].custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.setup_aw_list.[N].custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.setup_aw_list.[N].custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.setup_aw_list.[N].custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.setup_aw_list.[N].custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.setup_aw_list.[N].custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.setup_aw_list.[N].custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.setup_aw_list.[N].custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.setup_aw_list.[N].custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.setup_aw_list.[N].custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.setup_aw_list.[N].custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.setup_aw_list.[N].custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].description
    optional    string    body    描述
  --aw_instance.setup_aw_list.[N].error_info.error_content
    optional    string    body    错误内容的描述
  --aw_instance.setup_aw_list.[N].error_info.error_index
    optional    string    body    错误索引的描述
  --aw_instance.setup_aw_list.[N].error_info.error_point
    optional    string    body    错误点的描述
  --aw_instance.setup_aw_list.[N].error_info.high_light
    optional    boolean    body    是否高亮标识
  --aw_instance.setup_aw_list.[N].extra_info.childImportPackage.[N]
    optional    array<string>    body    子级导入的包
  --aw_instance.setup_aw_list.[N].extra_info.document_link
    optional    string    body    文档链接
  --aw_instance.setup_aw_list.[N].extra_info.http_method
    optional    string    body    http请求方法
  --aw_instance.setup_aw_list.[N].extra_info.http_url
    optional    string    body    HTTP请求的URL
  --aw_instance.setup_aw_list.[N].extra_info.importPackage.[N]
    optional    array<string>    body    导入的包
  --aw_instance.setup_aw_list.[N].extra_info.mock.mock_id
    optional    string    body    mock id
  --aw_instance.setup_aw_list.[N].extra_info.mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.setup_aw_list.[N].extra_info.mock.mock_url
    optional    string    body    mock url
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].description
    optional    string    body    参数描述
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].name
    optional    string    body    参数名称
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].node_id
    optional    string    body    节点id
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].oldName
    optional    string    body    旧名称
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].property
    optional    string    body    属性
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].type
    optional    string    body    类型
  --aw_instance.setup_aw_list.[N].extra_info.outputParam.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.setup_aw_list.[N].extra_info.param_dependent
    optional    string    body    参数依赖
  --aw_instance.setup_aw_list.[N].extra_info.summary
    optional    string    body    摘要
  --aw_instance.setup_aw_list.[N].from_outside
    optional    integer    body    该aw是否来自外部工程 0-no;1-yes
  --aw_instance.setup_aw_list.[N].hasLevel
    optional    integer    body    level
  --aw_instance.setup_aw_list.[N].header_array.[N]
    optional    array<object>    body    -
  --aw_instance.setup_aw_list.[N].his_script
    optional    string    body    值不为null表示老的IF判断语句；值为null表示新的IF判断语句
  --aw_instance.setup_aw_list.[N].id
    optional    string    body    id
  --aw_instance.setup_aw_list.[N].is_basic
    optional    integer    body    是否模板类型测试步骤 0：自定义URL配置类型；1：模板类型测试步骤
  --aw_instance.setup_aw_list.[N].is_contract_aw
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.setup_aw_list.[N].is_disabled
    optional    integer    body    是否被禁用 0-否；1-yes
  --aw_instance.setup_aw_list.[N].is_sectest_aw
    optional    integer    body    是否是安全测试aw
  --aw_instance.setup_aw_list.[N].level
    optional    integer    body    用例级别
  --aw_instance.setup_aw_list.[N].name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].param_dependent
    optional    string    body    参数依赖
  --aw_instance.setup_aw_list.[N].param_dependent_enabled
    optional    integer    body    是否启用参数依赖
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].maximum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].minimum
    optional    object    body    -
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].name
    optional    string    body    参数名
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].type
    optional    string    body    参数类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.setup_aw_list.[N].param_type_and_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.setup_aw_list.[N].projectId
    optional    string    body    工程id
  --aw_instance.setup_aw_list.[N].region
    optional    string    body    区域名称
  --aw_instance.setup_aw_list.[N].relation
    optional    string    body    awId层级关系
  --aw_instance.setup_aw_list.[N].relation_id
    optional    string    body    relation id
  --aw_instance.setup_aw_list.[N].relation_type
    optional    integer    body    映射类型 1-反向删除映射;2-用例自动添加的方向删除步骤
  --aw_instance.setup_aw_list.[N].retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.setup_aw_list.[N].retry_times
    optional    string    body    重试次数
  --aw_instance.setup_aw_list.[N].scriptName
    optional    string    body    获取脚本生成时，要使用的步骤名称
  --aw_instance.setup_aw_list.[N].service_and_stage
    optional    string    body    aw所来自工程的服务名和阶段名 fromOutside为1时该值有效
  --aw_instance.setup_aw_list.[N].special_type
    optional    integer    body    测试步骤来源
  --aw_instance.setup_aw_list.[N].update_time
    optional    string    body    更新时间
  --aw_instance.setup_aw_list.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.setup_aw_list.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.setup_aw_list.[N].update_user
    optional    string    body    更新人
  --aw_instance.setup_aw_list.[N].user_id
    optional    string    body    user id
  --aw_instance.setup_aw_list.[N].variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.setup_aw_list.[N].variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.setup_aw_list.[N].variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.setup_aw_list.[N].variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.setup_aw_list.[N].variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.setup_aw_list.[N].variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.setup_aw_list.[N].variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.setup_aw_list.[N].variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.setup_aw_list.[N].variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.setup_aw_list.[N].variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.setup_aw_list.[N].variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.setup_aw_list.[N].variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.setup_aw_list.[N].variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.setup_aw_list.[N].variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.setup_aw_list.[N].variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.setup_aw_list.[N].variable_list.[N].property
    optional    string    body    属性
  --aw_instance.setup_aw_list.[N].variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.setup_aw_list.[N].variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.setup_aw_list.[N].variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.setup_aw_list.[N].variable_list.[N].type
    optional    string    body    类型
  --aw_instance.setup_aw_list.[N].variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.teardown_aw_list.[N].alias_runaw
    optional    string    body    AW内容描述字段
  --aw_instance.teardown_aw_list.[N].authentication_info.access_key
    optional    string    body    访问密钥
  --aw_instance.teardown_aw_list.[N].authentication_info.secret_key
    optional    string    body    私钥
  --aw_instance.teardown_aw_list.[N].authentication_type
    optional    string    body    认证类型,0-无认证;1-aksk认证
  --aw_instance.teardown_aw_list.[N].aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.teardown_aw_list.[N].aw_id
    optional    string    body    aw id
  --aw_instance.teardown_aw_list.[N].aw_type
    optional    integer    body    aw类型 0-setup;1-test;2-teardown
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_code
    optional    string    body    aw代码, hasCode为1时有效
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_mark
    optional    integer    body    aw标记 0-normal；1-new；2-update 3-delete
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_operationid
    optional    string    body    接口的operationId
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_tags
    optional    string    body    接口的tags
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_type
    optional    integer    body    AW类型1-普通aw,2-组合aw,3-导入aw
  --aw_instance.teardown_aw_list.[N].basic_aw.aw_uniqueid
    optional    string    body    awOperationId_awTags的拼接
  --aw_instance.teardown_aw_list.[N].basic_aw.by_order
    optional    integer    body    顺序
  --aw_instance.teardown_aw_list.[N].basic_aw.create_time
    optional    string    body    创建时间
  --aw_instance.teardown_aw_list.[N].basic_aw.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.create_user
    optional    string    body    创建人
  --aw_instance.teardown_aw_list.[N].basic_aw.create_user_id
    optional    string    body    创建人id
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].awInsId
    optional    string    body    所属的AWInstance的ID
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time
    optional    string    body    创建时间
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].create_user
    optional    string    body    创建人
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].current_size
    optional    integer    body    当前大小
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].filePath
    optional    string    body    文件路径
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].id
    optional    string    body    id
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].originName
    optional    string    body    文件的原名
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].projectId
    optional    string    body    项目ID
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].region
    optional    string    body    区域名称
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].testcase_id
    optional    string    body    测试用例的唯一标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time
    optional    string    body    更新时间
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.custom_aw_libs.[N].update_user
    optional    string    body    更新人
  --aw_instance.teardown_aw_list.[N].basic_aw.delete_time
    optional    string    body    删除时间
  --aw_instance.teardown_aw_list.[N].basic_aw.delete_user
    optional    string    body    删除人
  --aw_instance.teardown_aw_list.[N].basic_aw.description
    optional    string    body    描述
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_check_point_list.[N].value
    optional    string    body    值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_retry_times
    optional    string    body    重试次数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].property
    optional    string    body    属性
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].type
    optional    string    body    类型
  --aw_instance.teardown_aw_list.[N].basic_aw.dft_variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.teardown_aw_list.[N].basic_aw.extra_info
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.group_name
    optional    string    body    组名
  --aw_instance.teardown_aw_list.[N].basic_aw.has_code
    optional    integer    body    是否自带代码 0-不自带代码，该aw依赖source字段中的源；1-自带代码
  --aw_instance.teardown_aw_list.[N].basic_aw.id
    optional    string    body    id
  --aw_instance.teardown_aw_list.[N].basic_aw.import_package.[N]
    optional    array<string>    body    导入的包
  --aw_instance.teardown_aw_list.[N].basic_aw.interface_label
    optional    string    body    接口的x-extend
  --aw_instance.teardown_aw_list.[N].basic_aw.is_favorite
    optional    integer    body    是否是当前工程的收藏aw，该字段不存数据库，每次获取时实时判断
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].description
    optional    string    body    参数描述
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].name
    optional    string    body    参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].node_id
    optional    string    body    节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].oldName
    optional    string    body    旧名称
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].property
    optional    string    body    属性
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].type
    optional    string    body    类型
  --aw_instance.teardown_aw_list.[N].basic_aw.keyword_variable_value.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.teardown_aw_list.[N].basic_aw.method
    optional    string    body    方法
  --aw_instance.teardown_aw_list.[N].basic_aw.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.nameView
    optional    string    body    aw在页面上显示的名字
  --aw_instance.teardown_aw_list.[N].basic_aw.origin_project
    optional    string    body    源工程信息，如果该aw是从其他工程过来的(继承或者copy to local)
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].description
    optional    string    body    参数描述
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].name
    optional    string    body    参数名称
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].property
    optional    string    body    属性
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].type
    optional    string    body    类型
  --aw_instance.teardown_aw_list.[N].basic_aw.output_param_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].name
    optional    string    body    参数名
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].basic_aw.param_type_and_dft_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].basic_aw.project_id
    optional    string    body    工程ID
  --aw_instance.teardown_aw_list.[N].basic_aw.protocol_type
    optional    string    body    协议类型 (http/dsf/other)
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.create_time
    optional    string    body    创建时间
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.create_user
    optional    string    body    创建人
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.document_link
    optional    string    body    文档链接
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.id
    optional    string    body    id
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.net_area.[N]
    optional    array<string>    body    蓝区:Blue,绿区:Green,黄区:Yellow
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.obs_temp_url
    optional    string    body    obs临时url
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.product_line
    optional    string    body    产品线
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_branch
    optional    string    body    仓库分支
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_lib_path
    optional    string    body    存公共aw依赖jar包的目录
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_password
    optional    string    body    仓库密码
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_private_key
    optional    string    body    仓库秘钥
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_url
    optional    string    body    仓库地址
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.repo_username
    optional    string    body    仓库用户名
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.update_time
    optional    string    body    更新时间
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib.update_user
    optional    string    body    更新人
  --aw_instance.teardown_aw_list.[N].basic_aw.public_aw_lib_id
    optional    string    body    所属公共aw库Id
  --aw_instance.teardown_aw_list.[N].basic_aw.region
    optional    string    body    区域名称
  --aw_instance.teardown_aw_list.[N].basic_aw.return_type
    optional    string    body    返回类型
  --aw_instance.teardown_aw_list.[N].basic_aw.root_id
    optional    string    body    root id
  --aw_instance.teardown_aw_list.[N].basic_aw.source
    optional    string    body    来源
  --aw_instance.teardown_aw_list.[N].basic_aw.special_type
    optional    integer    body    测试步骤来源
  --aw_instance.teardown_aw_list.[N].basic_aw.tmssCaseNumber
    optional    string    body    关键字管理的用例编号
  --aw_instance.teardown_aw_list.[N].basic_aw.tmss_case_id
    optional    string    body    关键字aw管理的用例ID
  --aw_instance.teardown_aw_list.[N].basic_aw.update_time
    optional    string    body    更新时间
  --aw_instance.teardown_aw_list.[N].basic_aw.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.teardown_aw_list.[N].basic_aw.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.teardown_aw_list.[N].basic_aw.update_user
    optional    string    body    更新人
  --aw_instance.teardown_aw_list.[N].basic_aw.warningMsg
    optional    string    body    警告信息
  --aw_instance.teardown_aw_list.[N].basic_aw.yamlName
    optional    string    body    所属yaml文件名称,该字段不存库，用来记录从哪个yaml文件导入
  --aw_instance.teardown_aw_list.[N].body_param_type
    optional    string    body    instance的参数body体类型：form/text
  --aw_instance.teardown_aw_list.[N].by_order
    optional    integer    body    顺序
  --aw_instance.teardown_aw_list.[N].changeSign
    optional    integer    body    change sign
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.teardown_aw_list.[N].check_point_list.[N].value
    optional    string    body    值
  --aw_instance.teardown_aw_list.[N].condition_statement
    optional    string    body    条件语句
  --aw_instance.teardown_aw_list.[N].condition_type
    optional    integer    body    条件类型 0-not condition;1-if begin;2-if
  --aw_instance.teardown_aw_list.[N].create_time
    optional    string    body    创建时间
  --aw_instance.teardown_aw_list.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.teardown_aw_list.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.teardown_aw_list.[N].create_user
    optional    string    body    创建人
  --aw_instance.teardown_aw_list.[N].custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.teardown_aw_list.[N].custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.teardown_aw_list.[N].custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.teardown_aw_list.[N].custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.teardown_aw_list.[N].custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.teardown_aw_list.[N].custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.teardown_aw_list.[N].custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.teardown_aw_list.[N].custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.teardown_aw_list.[N].custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.teardown_aw_list.[N].custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.teardown_aw_list.[N].custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].description
    optional    string    body    描述
  --aw_instance.teardown_aw_list.[N].error_info.error_content
    optional    string    body    错误内容的描述
  --aw_instance.teardown_aw_list.[N].error_info.error_index
    optional    string    body    错误索引的描述
  --aw_instance.teardown_aw_list.[N].error_info.error_point
    optional    string    body    错误点的描述
  --aw_instance.teardown_aw_list.[N].error_info.high_light
    optional    boolean    body    是否高亮标识
  --aw_instance.teardown_aw_list.[N].extra_info.childImportPackage.[N]
    optional    array<string>    body    子级导入的包
  --aw_instance.teardown_aw_list.[N].extra_info.document_link
    optional    string    body    文档链接
  --aw_instance.teardown_aw_list.[N].extra_info.http_method
    optional    string    body    http请求方法
  --aw_instance.teardown_aw_list.[N].extra_info.http_url
    optional    string    body    HTTP请求的URL
  --aw_instance.teardown_aw_list.[N].extra_info.importPackage.[N]
    optional    array<string>    body    导入的包
  --aw_instance.teardown_aw_list.[N].extra_info.mock.mock_id
    optional    string    body    mock id
  --aw_instance.teardown_aw_list.[N].extra_info.mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.teardown_aw_list.[N].extra_info.mock.mock_url
    optional    string    body    mock url
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].description
    optional    string    body    参数描述
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].name
    optional    string    body    参数名称
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].node_id
    optional    string    body    节点id
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].oldName
    optional    string    body    旧名称
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].property
    optional    string    body    属性
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].type
    optional    string    body    类型
  --aw_instance.teardown_aw_list.[N].extra_info.outputParam.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.teardown_aw_list.[N].extra_info.param_dependent
    optional    string    body    参数依赖
  --aw_instance.teardown_aw_list.[N].extra_info.summary
    optional    string    body    摘要
  --aw_instance.teardown_aw_list.[N].from_outside
    optional    integer    body    该aw是否来自外部工程 0-no;1-yes
  --aw_instance.teardown_aw_list.[N].hasLevel
    optional    integer    body    level
  --aw_instance.teardown_aw_list.[N].header_array.[N]
    optional    array<object>    body    -
  --aw_instance.teardown_aw_list.[N].his_script
    optional    string    body    值不为null表示老的IF判断语句；值为null表示新的IF判断语句
  --aw_instance.teardown_aw_list.[N].id
    optional    string    body    id
  --aw_instance.teardown_aw_list.[N].is_basic
    optional    integer    body    是否模板类型测试步骤 0：自定义URL配置类型；1：模板类型测试步骤
  --aw_instance.teardown_aw_list.[N].is_contract_aw
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].is_disabled
    optional    integer    body    是否被禁用 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].is_sectest_aw
    optional    integer    body    是否是安全测试aw
  --aw_instance.teardown_aw_list.[N].level
    optional    integer    body    用例级别
  --aw_instance.teardown_aw_list.[N].name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].param_dependent
    optional    string    body    参数依赖
  --aw_instance.teardown_aw_list.[N].param_dependent_enabled
    optional    integer    body    是否启用参数依赖
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].maximum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].minimum
    optional    object    body    -
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].name
    optional    string    body    参数名
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].type
    optional    string    body    参数类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.teardown_aw_list.[N].param_type_and_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.teardown_aw_list.[N].projectId
    optional    string    body    工程id
  --aw_instance.teardown_aw_list.[N].region
    optional    string    body    区域名称
  --aw_instance.teardown_aw_list.[N].relation
    optional    string    body    awId层级关系
  --aw_instance.teardown_aw_list.[N].relation_id
    optional    string    body    relation id
  --aw_instance.teardown_aw_list.[N].relation_type
    optional    integer    body    映射类型 1-反向删除映射;2-用例自动添加的方向删除步骤
  --aw_instance.teardown_aw_list.[N].retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.teardown_aw_list.[N].retry_times
    optional    string    body    重试次数
  --aw_instance.teardown_aw_list.[N].scriptName
    optional    string    body    获取脚本生成时，要使用的步骤名称
  --aw_instance.teardown_aw_list.[N].service_and_stage
    optional    string    body    aw所来自工程的服务名和阶段名 fromOutside为1时该值有效
  --aw_instance.teardown_aw_list.[N].special_type
    optional    integer    body    测试步骤来源
  --aw_instance.teardown_aw_list.[N].update_time
    optional    string    body    更新时间
  --aw_instance.teardown_aw_list.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.teardown_aw_list.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.teardown_aw_list.[N].update_user
    optional    string    body    更新人
  --aw_instance.teardown_aw_list.[N].user_id
    optional    string    body    user id
  --aw_instance.teardown_aw_list.[N].variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.teardown_aw_list.[N].variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.teardown_aw_list.[N].variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.teardown_aw_list.[N].variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.teardown_aw_list.[N].variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.teardown_aw_list.[N].variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.teardown_aw_list.[N].variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.teardown_aw_list.[N].variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.teardown_aw_list.[N].variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.teardown_aw_list.[N].variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.teardown_aw_list.[N].variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.teardown_aw_list.[N].variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.teardown_aw_list.[N].variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.teardown_aw_list.[N].variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.teardown_aw_list.[N].variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.teardown_aw_list.[N].variable_list.[N].property
    optional    string    body    属性
  --aw_instance.teardown_aw_list.[N].variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.teardown_aw_list.[N].variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.teardown_aw_list.[N].variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.teardown_aw_list.[N].variable_list.[N].type
    optional    string    body    类型
  --aw_instance.teardown_aw_list.[N].variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.test_aw_list.[N].alias_runaw
    optional    string    body    AW内容描述字段
  --aw_instance.test_aw_list.[N].authentication_info.access_key
    optional    string    body    访问密钥
  --aw_instance.test_aw_list.[N].authentication_info.secret_key
    optional    string    body    私钥
  --aw_instance.test_aw_list.[N].authentication_type
    optional    string    body    认证类型,0-无认证;1-aksk认证
  --aw_instance.test_aw_list.[N].aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.test_aw_list.[N].aw_id
    optional    string    body    aw id
  --aw_instance.test_aw_list.[N].aw_type
    optional    integer    body    aw类型 0-setup;1-test;2-teardown
  --aw_instance.test_aw_list.[N].basic_aw.aw_code
    optional    string    body    aw代码, hasCode为1时有效
  --aw_instance.test_aw_list.[N].basic_aw.aw_description
    optional    string    body    脚本模板描述信息，在用例更新时添加
  --aw_instance.test_aw_list.[N].basic_aw.aw_mark
    optional    integer    body    aw标记 0-normal；1-new；2-update 3-delete
  --aw_instance.test_aw_list.[N].basic_aw.aw_operationid
    optional    string    body    接口的operationId
  --aw_instance.test_aw_list.[N].basic_aw.aw_tags
    optional    string    body    接口的tags
  --aw_instance.test_aw_list.[N].basic_aw.aw_type
    optional    integer    body    AW类型1-普通aw,2-组合aw,3-导入aw
  --aw_instance.test_aw_list.[N].basic_aw.aw_uniqueid
    optional    string    body    awOperationId_awTags的拼接
  --aw_instance.test_aw_list.[N].basic_aw.by_order
    optional    integer    body    顺序
  --aw_instance.test_aw_list.[N].basic_aw.create_time
    optional    string    body    创建时间
  --aw_instance.test_aw_list.[N].basic_aw.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.test_aw_list.[N].basic_aw.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.create_user
    optional    string    body    创建人
  --aw_instance.test_aw_list.[N].basic_aw.create_user_id
    optional    string    body    创建人id
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].awInsId
    optional    string    body    所属的AWInstance的ID
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time
    optional    string    body    创建时间
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].create_user
    optional    string    body    创建人
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].current_size
    optional    integer    body    当前大小
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].filePath
    optional    string    body    文件路径
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].id
    optional    string    body    id
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].originName
    optional    string    body    文件的原名
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].projectId
    optional    string    body    项目ID
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].region
    optional    string    body    区域名称
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].testcase_id
    optional    string    body    测试用例的唯一标识符
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time
    optional    string    body    更新时间
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.custom_aw_libs.[N].update_user
    optional    string    body    更新人
  --aw_instance.test_aw_list.[N].basic_aw.delete_time
    optional    string    body    删除时间
  --aw_instance.test_aw_list.[N].basic_aw.delete_user
    optional    string    body    删除人
  --aw_instance.test_aw_list.[N].basic_aw.description
    optional    string    body    描述
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_check_point_list.[N].value
    optional    string    body    值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].basic_aw.dft_retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.test_aw_list.[N].basic_aw.dft_retry_times
    optional    string    body    重试次数
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].property
    optional    string    body    属性
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].type
    optional    string    body    类型
  --aw_instance.test_aw_list.[N].basic_aw.dft_variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.test_aw_list.[N].basic_aw.extra_info
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.group_name
    optional    string    body    组名
  --aw_instance.test_aw_list.[N].basic_aw.has_code
    optional    integer    body    是否自带代码 0-不自带代码，该aw依赖source字段中的源；1-自带代码
  --aw_instance.test_aw_list.[N].basic_aw.id
    optional    string    body    id
  --aw_instance.test_aw_list.[N].basic_aw.import_package.[N]
    optional    array<string>    body    导入的包
  --aw_instance.test_aw_list.[N].basic_aw.interface_label
    optional    string    body    接口的x-extend
  --aw_instance.test_aw_list.[N].basic_aw.is_favorite
    optional    integer    body    是否是当前工程的收藏aw，该字段不存数据库，每次获取时实时判断
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].description
    optional    string    body    参数描述
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].name
    optional    string    body    参数名称
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].node_id
    optional    string    body    节点id
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].oldName
    optional    string    body    旧名称
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].property
    optional    string    body    属性
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].type
    optional    string    body    类型
  --aw_instance.test_aw_list.[N].basic_aw.keyword_variable_value.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.test_aw_list.[N].basic_aw.method
    optional    string    body    方法
  --aw_instance.test_aw_list.[N].basic_aw.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.nameView
    optional    string    body    aw在页面上显示的名字
  --aw_instance.test_aw_list.[N].basic_aw.origin_project
    optional    string    body    源工程信息，如果该aw是从其他工程过来的(继承或者copy to local)
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].description
    optional    string    body    参数描述
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].name
    optional    string    body    参数名称
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].property
    optional    string    body    属性
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].type
    optional    string    body    类型
  --aw_instance.test_aw_list.[N].basic_aw.output_param_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].name
    optional    string    body    参数名
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].basic_aw.param_type_and_dft_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].basic_aw.project_id
    optional    string    body    工程ID
  --aw_instance.test_aw_list.[N].basic_aw.protocol_type
    optional    string    body    协议类型 (http/dsf/other)
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.create_time
    optional    string    body    创建时间
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.create_user
    optional    string    body    创建人
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.document_link
    optional    string    body    文档链接
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.id
    optional    string    body    id
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.net_area.[N]
    optional    array<string>    body    蓝区:Blue,绿区:Green,黄区:Yellow
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.obs_temp_url
    optional    string    body    obs临时url
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.product_line
    optional    string    body    产品线
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_branch
    optional    string    body    仓库分支
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_lib_path
    optional    string    body    存公共aw依赖jar包的目录
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_password
    optional    string    body    仓库密码
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_private_key
    optional    string    body    仓库秘钥
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_url
    optional    string    body    仓库地址
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.repo_username
    optional    string    body    仓库用户名
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.update_time
    optional    string    body    更新时间
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib.update_user
    optional    string    body    更新人
  --aw_instance.test_aw_list.[N].basic_aw.public_aw_lib_id
    optional    string    body    所属公共aw库Id
  --aw_instance.test_aw_list.[N].basic_aw.region
    optional    string    body    区域名称
  --aw_instance.test_aw_list.[N].basic_aw.return_type
    optional    string    body    返回类型
  --aw_instance.test_aw_list.[N].basic_aw.root_id
    optional    string    body    root id
  --aw_instance.test_aw_list.[N].basic_aw.source
    optional    string    body    来源
  --aw_instance.test_aw_list.[N].basic_aw.special_type
    optional    integer    body    测试步骤来源
  --aw_instance.test_aw_list.[N].basic_aw.tmssCaseNumber
    optional    string    body    关键字管理的用例编号
  --aw_instance.test_aw_list.[N].basic_aw.tmss_case_id
    optional    string    body    关键字aw管理的用例ID
  --aw_instance.test_aw_list.[N].basic_aw.update_time
    optional    string    body    更新时间
  --aw_instance.test_aw_list.[N].basic_aw.update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.test_aw_list.[N].basic_aw.update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.test_aw_list.[N].basic_aw.update_user
    optional    string    body    更新人
  --aw_instance.test_aw_list.[N].basic_aw.warningMsg
    optional    string    body    警告信息
  --aw_instance.test_aw_list.[N].basic_aw.yamlName
    optional    string    body    所属yaml文件名称,该字段不存库，用来记录从哪个yaml文件导入
  --aw_instance.test_aw_list.[N].body_param_type
    optional    string    body    instance的参数body体类型：form/text
  --aw_instance.test_aw_list.[N].by_order
    optional    integer    body    顺序
  --aw_instance.test_aw_list.[N].changeSign
    optional    integer    body    change sign
  --aw_instance.test_aw_list.[N].check_point_list.[N].comparison
    optional    string    body    运算符
  --aw_instance.test_aw_list.[N].check_point_list.[N].description
    optional    string    body    描述信息
  --aw_instance.test_aw_list.[N].check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].check_point_list.[N].property
    optional    string    body    属性名称
  --aw_instance.test_aw_list.[N].check_point_list.[N].value
    optional    string    body    值
  --aw_instance.test_aw_list.[N].condition_statement
    optional    string    body    条件语句
  --aw_instance.test_aw_list.[N].condition_type
    optional    integer    body    条件类型 0-not condition;1-if begin;2-if
  --aw_instance.test_aw_list.[N].create_time
    optional    string    body    创建时间
  --aw_instance.test_aw_list.[N].create_time_stamp
    optional    integer    body    创建时间戳
  --aw_instance.test_aw_list.[N].create_time_string
    optional    string    body    创建时间字符串
  --aw_instance.test_aw_list.[N].create_user
    optional    string    body    创建人
  --aw_instance.test_aw_list.[N].custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.test_aw_list.[N].custom_header.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].custom_header.[N].description
    optional    string    body    aw参数描述
  --aw_instance.test_aw_list.[N].custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.test_aw_list.[N].custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.test_aw_list.[N].custom_header.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.test_aw_list.[N].custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.test_aw_list.[N].custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.test_aw_list.[N].custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.test_aw_list.[N].custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.test_aw_list.[N].custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].custom_header.[N].item.maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].custom_header.[N].item.minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].custom_header.[N].item.type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].custom_header.[N].maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].custom_header.[N].minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.test_aw_list.[N].custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.test_aw_list.[N].custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.test_aw_list.[N].custom_header.[N].name
    optional    string    body    参数名
  --aw_instance.test_aw_list.[N].custom_header.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].custom_header.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.test_aw_list.[N].custom_header.[N].type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].description
    optional    string    body    描述
  --aw_instance.test_aw_list.[N].error_info.error_content
    optional    string    body    错误内容的描述
  --aw_instance.test_aw_list.[N].error_info.error_index
    optional    string    body    错误索引的描述
  --aw_instance.test_aw_list.[N].error_info.error_point
    optional    string    body    错误点的描述
  --aw_instance.test_aw_list.[N].error_info.high_light
    optional    boolean    body    是否高亮标识
  --aw_instance.test_aw_list.[N].extra_info.childImportPackage.[N]
    optional    array<string>    body    子级导入的包
  --aw_instance.test_aw_list.[N].extra_info.document_link
    optional    string    body    文档链接
  --aw_instance.test_aw_list.[N].extra_info.http_method
    optional    string    body    http请求方法
  --aw_instance.test_aw_list.[N].extra_info.http_url
    optional    string    body    HTTP请求的URL
  --aw_instance.test_aw_list.[N].extra_info.importPackage.[N]
    optional    array<string>    body    导入的包
  --aw_instance.test_aw_list.[N].extra_info.mock.mock_id
    optional    string    body    mock id
  --aw_instance.test_aw_list.[N].extra_info.mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.test_aw_list.[N].extra_info.mock.mock_url
    optional    string    body    mock url
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].description
    optional    string    body    参数描述
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].name
    optional    string    body    参数名称
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].node_id
    optional    string    body    节点id
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].oldName
    optional    string    body    旧名称
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].property
    optional    string    body    属性
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].type
    optional    string    body    类型
  --aw_instance.test_aw_list.[N].extra_info.outputParam.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --aw_instance.test_aw_list.[N].extra_info.param_dependent
    optional    string    body    参数依赖
  --aw_instance.test_aw_list.[N].extra_info.summary
    optional    string    body    摘要
  --aw_instance.test_aw_list.[N].from_outside
    optional    integer    body    该aw是否来自外部工程 0-no;1-yes
  --aw_instance.test_aw_list.[N].hasLevel
    optional    integer    body    level
  --aw_instance.test_aw_list.[N].header_array.[N]
    optional    array<object>    body    -
  --aw_instance.test_aw_list.[N].his_script
    optional    string    body    值不为null表示老的IF判断语句；值为null表示新的IF判断语句
  --aw_instance.test_aw_list.[N].id
    optional    string    body    id
  --aw_instance.test_aw_list.[N].is_basic
    optional    integer    body    是否模板类型测试步骤 0：自定义URL配置类型；1：模板类型测试步骤
  --aw_instance.test_aw_list.[N].is_contract_aw
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.test_aw_list.[N].is_disabled
    optional    integer    body    是否被禁用 0-否；1-yes
  --aw_instance.test_aw_list.[N].is_sectest_aw
    optional    integer    body    是否是安全测试aw
  --aw_instance.test_aw_list.[N].level
    optional    integer    body    用例级别
  --aw_instance.test_aw_list.[N].name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].param_dependent
    optional    string    body    参数依赖
  --aw_instance.test_aw_list.[N].param_dependent_enabled
    optional    integer    body    是否启用参数依赖
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].description
    optional    string    body    aw参数描述
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.defaultValue
    optional    string    body    默认值
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.enum_type
    optional    string    body    枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.format
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].maximum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].minLength
    optional    integer    body    String类型最小长度
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].minimum
    optional    object    body    -
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].mock.mock_id
    optional    string    body    mock id
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].mock.mock_url
    optional    string    body    mock url
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].name
    optional    string    body    参数名
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].pattern
    optional    string    body    num和String有效
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].required
    optional    boolean    body    是否必需参数
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].type
    optional    string    body    参数类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.message
    optional    string    body    消息
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.result
    optional    string    body    结果
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].validate_rule.x_example
    optional    string    body    示例
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --aw_instance.test_aw_list.[N].param_type_and_value.[N].xChoiceValue
    optional    string    body    choice选择关系
  --aw_instance.test_aw_list.[N].projectId
    optional    string    body    工程id
  --aw_instance.test_aw_list.[N].region
    optional    string    body    区域名称
  --aw_instance.test_aw_list.[N].relation
    optional    string    body    awId层级关系
  --aw_instance.test_aw_list.[N].relation_id
    optional    string    body    relation id
  --aw_instance.test_aw_list.[N].relation_type
    optional    integer    body    映射类型 1-反向删除映射;2-用例自动添加的方向删除步骤
  --aw_instance.test_aw_list.[N].retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待
  --aw_instance.test_aw_list.[N].retry_times
    optional    string    body    重试次数
  --aw_instance.test_aw_list.[N].scriptName
    optional    string    body    获取脚本生成时，要使用的步骤名称
  --aw_instance.test_aw_list.[N].service_and_stage
    optional    string    body    aw所来自工程的服务名和阶段名 fromOutside为1时该值有效
  --aw_instance.test_aw_list.[N].special_type
    optional    integer    body    测试步骤来源
  --aw_instance.test_aw_list.[N].update_time
    optional    string    body    更新时间
  --aw_instance.test_aw_list.[N].update_time_stamp
    optional    integer    body    更新时间戳
  --aw_instance.test_aw_list.[N].update_time_string
    optional    string    body    更新时间字符串
  --aw_instance.test_aw_list.[N].update_user
    optional    string    body    更新人
  --aw_instance.test_aw_list.[N].user_id
    optional    string    body    user id
  --aw_instance.test_aw_list.[N].variable_list.[N].by_order
    optional    integer    body    节点顺序
  --aw_instance.test_aw_list.[N].variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --aw_instance.test_aw_list.[N].variable_list.[N].description
    optional    string    body    参数描述
  --aw_instance.test_aw_list.[N].variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --aw_instance.test_aw_list.[N].variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --aw_instance.test_aw_list.[N].variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --aw_instance.test_aw_list.[N].variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --aw_instance.test_aw_list.[N].variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --aw_instance.test_aw_list.[N].variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --aw_instance.test_aw_list.[N].variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --aw_instance.test_aw_list.[N].variable_list.[N].name
    optional    string    body    参数名称
  --aw_instance.test_aw_list.[N].variable_list.[N].node_id
    optional    string    body    节点id
  --aw_instance.test_aw_list.[N].variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --aw_instance.test_aw_list.[N].variable_list.[N].oldName
    optional    string    body    旧名称
  --aw_instance.test_aw_list.[N].variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --aw_instance.test_aw_list.[N].variable_list.[N].property
    optional    string    body    属性
  --aw_instance.test_aw_list.[N].variable_list.[N].regex
    optional    string    body    内置函数枚举
  --aw_instance.test_aw_list.[N].variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --aw_instance.test_aw_list.[N].variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --aw_instance.test_aw_list.[N].variable_list.[N].type
    optional    string    body    类型
  --aw_instance.test_aw_list.[N].variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --case_type
    optional    integer    body    用例类型：0商用现有类型，1从内部导过来的用例类型
  --case_variable_list.[N].by_order
    optional    integer    body    节点顺序
  --case_variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --case_variable_list.[N].description
    optional    string    body    参数描述
  --case_variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --case_variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --case_variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --case_variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --case_variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --case_variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --case_variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --case_variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --case_variable_list.[N].name
    optional    string    body    参数名称
  --case_variable_list.[N].node_id
    optional    string    body    节点id
  --case_variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --case_variable_list.[N].oldName
    optional    string    body    旧名称
  --case_variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --case_variable_list.[N].property
    optional    string    body    属性
  --case_variable_list.[N].regex
    optional    string    body    内置函数枚举
  --case_variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --case_variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --case_variable_list.[N].type
    optional    string    body    类型
  --case_variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --demoFlag
    optional    string    body    演示标志
  --errorStep.[N]
    optional    array<integer>    body    错误测试阶段
  --id
    optional    string    body    id
  --import_info_list.[N]
    optional    array<string>    body    import信息List
  --isKeyWord
    optional    integer    body    是否设置为关键字操作
  --isSync
    optional    boolean    body    是否同步
  --issueId
    optional    string    body    问题ID
  --name
    optional    string    body    名称
  --old_tmss_case_uri
    optional    string    body    被复制用例的tmsscaseuri
  --old_tmss_case_uri_list.[N]
    optional    array<string>    body    被复制用例的tmsscaseuri列表，内部使用
  --package_name
    optional    string    body    包名
  --planId
    optional    string    body    计划ID
  --project_id
    optional    string    body    工程ID
  --releaseDev
    optional    string    body    新服务新建用例版本号
  --script_name
    optional    string    body    脚本名(类名)
  --script_path
    optional    string    body    脚本路径
  --source
    optional    string    body    来源
  --sourceWay
    optional    string    body    来源的方式
  --src_tmss_case_uri
    optional    string    body    选择用例中测试步骤生成关键字时的原用例tmssCaseUri
  --tmss_case_uri
    optional    string    body    tmss用例uri
  --tmss_feature_uri
    optional    string    body    tmss用例uri
  --tmss_property.activity_id
    optional    string    body    活动id
  --tmss_property.applied_product
    optional    string    body    应用产品
  --tmss_property.author
    optional    string    body    创建人
  --tmss_property.auto_type
    optional    string    body    自动化类型
  --tmss_property.cataId
    optional    string    body    用例分类ID
  --tmss_property.creation_date
    optional    string    body    创建日期
  --tmss_property.custom_field_1
    optional    string    body    -
  --tmss_property.custom_field_10
    optional    string    body    -
  --tmss_property.custom_field_11
    optional    string    body    -
  --tmss_property.custom_field_12
    optional    string    body    -
  --tmss_property.custom_field_13
    optional    string    body    -
  --tmss_property.custom_field_14
    optional    string    body    -
  --tmss_property.custom_field_15
    optional    string    body    -
  --tmss_property.custom_field_16
    optional    string    body    -
  --tmss_property.custom_field_17
    optional    string    body    -
  --tmss_property.custom_field_18
    optional    string    body    -
  --tmss_property.custom_field_19
    optional    string    body    -
  --tmss_property.custom_field_2
    optional    string    body    -
  --tmss_property.custom_field_20
    optional    string    body    -
  --tmss_property.custom_field_21
    optional    string    body    -
  --tmss_property.custom_field_22
    optional    string    body    -
  --tmss_property.custom_field_23
    optional    string    body    -
  --tmss_property.custom_field_24
    optional    string    body    -
  --tmss_property.custom_field_25
    optional    string    body    -
  --tmss_property.custom_field_3
    optional    string    body    -
  --tmss_property.custom_field_4
    optional    string    body    -
  --tmss_property.custom_field_5
    optional    string    body    -
  --tmss_property.custom_field_6
    optional    string    body    -
  --tmss_property.custom_field_7
    optional    string    body    -
  --tmss_property.custom_field_8
    optional    string    body    -
  --tmss_property.custom_field_9
    optional    string    body    -
  --tmss_property.description
    optional    string    body    描述
  --tmss_property.dr_relationid
    optional    string    body    dr关系ID
  --tmss_property.env_type
    optional    string    body    环境类型
  --tmss_property.exe_platform
    optional    string    body    执行平台
  --tmss_property.expect_output
    optional    string    body    内部预期输出
  --tmss_property.feature_path
    optional    string    body    特性路径
  --tmss_property.isKeyWord
    optional    integer    body    是否为关键字
  --tmss_property.is_contract_testcase
    optional    string    body    是否为合同测试用例
  --tmss_property.is_paraValidator_testcase
    optional    string    body    是否为参数校验测试用例
  --tmss_property.labelId.[N]
    optional    array<string>    body    标签ID列表
  --tmss_property.last_modified
    optional    string    body    最后修改时间
  --tmss_property.last_modifier
    optional    string    body    最后修改人
  --tmss_property.last_result
    optional    string    body    最后的结果
  --tmss_property.level
    optional    integer    body    用例级别
  --tmss_property.market
    optional    string    body    市场
  --tmss_property.moduleId
    optional    string    body    模块ID
  --tmss_property.name
    optional    string    body    用例名称
  --tmss_property.networkScriptName
    optional    string    body    公共aw和项目的关联关系
  --tmss_property.node_name
    optional    string    body    节点名称
  --tmss_property.number
    optional    string    body    用例编号
  --tmss_property.originUri
    optional    string    body    原始的uri
  --tmss_property.owner
    optional    string    body    测试的所有者
  --tmss_property.ownerId
    optional    string    body    所有者ID
  --tmss_property.preparation
    optional    string    body    测试前置条件
  --tmss_property.releaseDev
    optional    string    body    新服务新建用例版本号
  --tmss_property.releaseId
    optional    string    body    发布ID
  --tmss_property.remark
    optional    string    body    备注
  --tmss_property.stage
    optional    string    body    阶段
  --tmss_property.steps.[N].expectResult
    optional    string    body    测试步骤
  --tmss_property.steps.[N].testStep
    optional    string    body    预期结果对象
  --tmss_property.svnScriptPath
    optional    string    body    脚本路径
  --tmss_property.tags
    optional    string    body    标签
  --tmss_property.test_feature
    optional    string    body    测试特性
  --tmss_property.test_step
    optional    string    body    内部测试步骤
  --tmss_property.test_type
    optional    integer    body    测试类型
  --tmss_property.uri
    optional    string    body    用例基线Uri(BAM 接口覆盖率迭代下用例信息获取用)
  --type
    optional    string    body    类型
  --variableGroupId
    optional    string    body    环境参数分组id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateTestCaseAndScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateTestCaseAndScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "activity_id": "string",
    "addToPlan": true,
    "aw_cata_list": [
      {
        "aw_dir": "string",
        "cata_type": 0,
        "create_time": "2020-08-18 11:36:49",
        "create_user": "zhangsan",
        "create_user_id": "string",
        "desc": "string",
        "extra_info": "string",
        "id": "14771d9123bc4188bf1a70913ab2cbff",
        "is_folder": "string",
        "name": "string",
        "nameView": "string",
        "parent_id": "string",
        "project_id": "string",
        "refCnt": 0,
        "region": "string",
        "update_time": "2020-08-18 11:36:49",
        "update_user": "lisi"
      }
    ],
    "aw_instance": {
      "setup_aw_list": [
        {
          "alias_runaw": "string",
          "authentication_info": {
            "access_key": "string",
            "secret_key": "string"
          },
          "authentication_type": "string",
          "aw_description": "string",
          "aw_id": "string",
          "aw_type": 0,
          "basic_aw": {
            "aw_code": "string",
            "aw_description": "string",
            "aw_mark": 0,
            "aw_operationid": "string",
            "aw_tags": "string",
            "aw_type": 0,
            "aw_uniqueid": "string",
            "by_order": 0,
            "create_time": "2020-08-18 11:36:49",
            "create_time_stamp": 0,
            "create_time_string": "string",
            "create_user": "zhangsan",
            "create_user_id": "string",
            "custom_aw_libs": [
              {
                "awInsId": "string",
                "create_time": "2020-08-18 11:36:49",
                "create_time_stamp": 0,
                "create_time_string": "string",
                "create_user": "zhangsan",
                "current_size": 0,
                "filePath": "string",
                "id": "14771d9123bc4188bf1a70913ab2cbff",
                "name": "string",
                "originName": "string",
                "projectId": "string",
                "region": "string",
                "testcase_id": "string",
                "update_time": "2020-08-18 11:36:49",
                "update_time_stamp": 0,
                "update_time_string": "string",
                "update_user": "lisi"
              }
            ],
            "delete_time": "2020-08-18 11:36:49",
            "delete_user": "lisi",
            "description": "string",
            "dft_check_point_list": [
              {
                "comparison": "string",
                "description": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "property": "string",
                "value": "string"
              }
            ],
            "dft_custom_header": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "dft_retry_interval": "string",
            "dft_retry_times": "string",
            "dft_variable_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "extra_info": {},
            "group_name": "string",
            "has_code": 0,
            "id": "14771d9123bc4188bf1a70913ab2cbff",
            "import_package": [
              {}
            ],
            "interface_label": "string",
            "is_favorite": 0,
            "keyword_variable_value": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "method": "string",
            "name": "string",
            "nameView": "string",
            "origin_project": "string",
            "output_param_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_type_and_dft_value": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "project_id": "string",
            "protocol_type": "string",
            "public_aw_lib": {
              "create_time": "2020-08-18 11:36:49",
              "create_time_stamp": 0,
              "create_time_string": "string",
              "create_user": "zhangsan",
              "document_link": "string",
              "id": "14771d9123bc4188bf1a70913ab2cbff",
              "name": "string",
              "net_area": [
                {}
              ],
              "obs_temp_url": "string",
              "product_line": "string",
              "repo_branch": "string",
              "repo_lib_path": "string",
              "repo_password": "string",
              "repo_private_key": "string",
              "repo_url": "string",
              "repo_username": "string",
              "update_time": "2020-08-18 11:36:49",
              "update_time_stamp": 0,
              "update_time_string": "string",
              "update_user": "lisi"
            },
            "public_aw_lib_id": "string",
            "region": "string",
            "return_type": "string",
            "root_id": "string",
            "source": "string",
            "special_type": 0,
            "tmssCaseNumber": "string",
            "tmss_case_id": "string",
            "update_time": "2020-08-18 11:36:49",
            "update_time_stamp": 0,
            "update_time_string": "string",
            "update_user": "lisi",
            "warningMsg": "string",
            "yamlName": "string"
          },
          "body_param_type": "string",
          "by_order": 0,
          "changeSign": 0,
          "check_point_list": [
            {
              "comparison": "string",
              "description": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "property": "string",
              "value": "string"
            }
          ],
          "condition_statement": "string",
          "condition_type": 0,
          "create_time": "2020-08-18 11:36:49",
          "create_time_stamp": 0,
          "create_time_string": "string",
          "create_user": "zhangsan",
          "custom_header": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "description": "string",
          "error_info": {
            "error_content": "string",
            "error_index": "string",
            "error_point": "string",
            "high_light": true
          },
          "extra_info": {
            "childImportPackage": [
              {}
            ],
            "document_link": "string",
            "http_method": "string",
            "http_url": "string",
            "importPackage": [
              {}
            ],
            "mock": {
              "mock_id": "string",
              "mock_switch": true,
              "mock_url": "string"
            },
            "outputParam": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_dependent": "string",
            "summary": "string"
          },
          "from_outside": 0,
          "hasLevel": 0,
          "header_array": [
            {}
          ],
          "his_script": "string",
          "id": "14771d9123bc4188bf1a70913ab2cbff",
          "is_basic": 0,
          "is_contract_aw": 0,
          "is_disabled": 0,
          "is_sectest_aw": 0,
          "level": 0,
          "name": "string",
          "param_dependent": "string",
          "param_dependent_enabled": 0,
          "param_type_and_value": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "projectId": "string",
          "region": "string",
          "relation": "string",
          "relation_id": "string",
          "relation_type": 0,
          "retry_interval": "string",
          "retry_times": "string",
          "scriptName": "string",
          "service_and_stage": "string",
          "special_type": 0,
          "update_time": "2020-08-18 11:36:49",
          "update_time_stamp": 0,
          "update_time_string": "string",
          "update_user": "lisi",
          "user_id": "string",
          "variable_list": [
            {
              "by_order": 0,
              "currentPermission": "string",
              "description": "string",
              "dynamicParam": "string",
              "dynamicParamFlag": true,
              "functionParams": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "isSensitiveInfo": true,
              "isSensitiveModified": true,
              "is_out_put": true,
              "name": "string",
              "node_id": "string",
              "node_type": 0,
              "oldName": "string",
              "parent_node_id": "string",
              "property": "string",
              "regex": "string",
              "sensitiveInfoSetterTime": "string",
              "sensitiveInfoSetterUser": "string",
              "type": "string",
              "variableType": 0
            }
          ]
        }
      ],
      "teardown_aw_list": [
        {
          "alias_runaw": "string",
          "authentication_info": {
            "access_key": "string",
            "secret_key": "string"
          },
          "authentication_type": "string",
          "aw_description": "string",
          "aw_id": "string",
          "aw_type": 0,
          "basic_aw": {
            "aw_code": "string",
            "aw_description": "string",
            "aw_mark": 0,
            "aw_operationid": "string",
            "aw_tags": "string",
            "aw_type": 0,
            "aw_uniqueid": "string",
            "by_order": 0,
            "create_time": "2020-08-18 11:36:49",
            "create_time_stamp": 0,
            "create_time_string": "string",
            "create_user": "zhangsan",
            "create_user_id": "string",
            "custom_aw_libs": [
              {
                "awInsId": "string",
                "create_time": "2020-08-18 11:36:49",
                "create_time_stamp": 0,
                "create_time_string": "string",
                "create_user": "zhangsan",
                "current_size": 0,
                "filePath": "string",
                "id": "14771d9123bc4188bf1a70913ab2cbff",
                "name": "string",
                "originName": "string",
                "projectId": "string",
                "region": "string",
                "testcase_id": "string",
                "update_time": "2020-08-18 11:36:49",
                "update_time_stamp": 0,
                "update_time_string": "string",
                "update_user": "lisi"
              }
            ],
            "delete_time": "2020-08-18 11:36:49",
            "delete_user": "lisi",
            "description": "string",
            "dft_check_point_list": [
              {
                "comparison": "string",
                "description": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "property": "string",
                "value": "string"
              }
            ],
            "dft_custom_header": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "dft_retry_interval": "string",
            "dft_retry_times": "string",
            "dft_variable_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "extra_info": {},
            "group_name": "string",
            "has_code": 0,
            "id": "14771d9123bc4188bf1a70913ab2cbff",
            "import_package": [
              {}
            ],
            "interface_label": "string",
            "is_favorite": 0,
            "keyword_variable_value": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "method": "string",
            "name": "string",
            "nameView": "string",
            "origin_project": "string",
            "output_param_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_type_and_dft_value": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "project_id": "string",
            "protocol_type": "string",
            "public_aw_lib": {
              "create_time": "2020-08-18 11:36:49",
              "create_time_stamp": 0,
              "create_time_string": "string",
              "create_user": "zhangsan",
              "document_link": "string",
              "id": "14771d9123bc4188bf1a70913ab2cbff",
              "name": "string",
              "net_area": [
                {}
              ],
              "obs_temp_url": "string",
              "product_line": "string",
              "repo_branch": "string",
              "repo_lib_path": "string",
              "repo_password": "string",
              "repo_private_key": "string",
              "repo_url": "string",
              "repo_username": "string",
              "update_time": "2020-08-18 11:36:49",
              "update_time_stamp": 0,
              "update_time_string": "string",
              "update_user": "lisi"
            },
            "public_aw_lib_id": "string",
            "region": "string",
            "return_type": "string",
            "root_id": "string",
            "source": "string",
            "special_type": 0,
            "tmssCaseNumber": "string",
            "tmss_case_id": "string",
            "update_time": "2020-08-18 11:36:49",
            "update_time_stamp": 0,
            "update_time_string": "string",
            "update_user": "lisi",
            "warningMsg": "string",
            "yamlName": "string"
          },
          "body_param_type": "string",
          "by_order": 0,
          "changeSign": 0,
          "check_point_list": [
            {
              "comparison": "string",
              "description": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "property": "string",
              "value": "string"
            }
          ],
          "condition_statement": "string",
          "condition_type": 0,
          "create_time": "2020-08-18 11:36:49",
          "create_time_stamp": 0,
          "create_time_string": "string",
          "create_user": "zhangsan",
          "custom_header": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "description": "string",
          "error_info": {
            "error_content": "string",
            "error_index": "string",
            "error_point": "string",
            "high_light": true
          },
          "extra_info": {
            "childImportPackage": [
              {}
            ],
            "document_link": "string",
            "http_method": "string",
            "http_url": "string",
            "importPackage": [
              {}
            ],
            "mock": {
              "mock_id": "string",
              "mock_switch": true,
              "mock_url": "string"
            },
            "outputParam": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_dependent": "string",
            "summary": "string"
          },
          "from_outside": 0,
          "hasLevel": 0,
          "header_array": [
            {}
          ],
          "his_script": "string",
          "id": "14771d9123bc4188bf1a70913ab2cbff",
          "is_basic": 0,
          "is_contract_aw": 0,
          "is_disabled": 0,
          "is_sectest_aw": 0,
          "level": 0,
          "name": "string",
          "param_dependent": "string",
          "param_dependent_enabled": 0,
          "param_type_and_value": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "projectId": "string",
          "region": "string",
          "relation": "string",
          "relation_id": "string",
          "relation_type": 0,
          "retry_interval": "string",
          "retry_times": "string",
          "scriptName": "string",
          "service_and_stage": "string",
          "special_type": 0,
          "update_time": "2020-08-18 11:36:49",
          "update_time_stamp": 0,
          "update_time_string": "string",
          "update_user": "lisi",
          "user_id": "string",
          "variable_list": [
            {
              "by_order": 0,
              "currentPermission": "string",
              "description": "string",
              "dynamicParam": "string",
              "dynamicParamFlag": true,
              "functionParams": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "isSensitiveInfo": true,
              "isSensitiveModified": true,
              "is_out_put": true,
              "name": "string",
              "node_id": "string",
              "node_type": 0,
              "oldName": "string",
              "parent_node_id": "string",
              "property": "string",
              "regex": "string",
              "sensitiveInfoSetterTime": "string",
              "sensitiveInfoSetterUser": "string",
              "type": "string",
              "variableType": 0
            }
          ]
        }
      ],
      "test_aw_list": [
        {
          "alias_runaw": "string",
          "authentication_info": {
            "access_key": "string",
            "secret_key": "string"
          },
          "authentication_type": "string",
          "aw_description": "string",
          "aw_id": "string",
          "aw_type": 0,
          "basic_aw": {
            "aw_code": "string",
            "aw_description": "string",
            "aw_mark": 0,
            "aw_operationid": "string",
            "aw_tags": "string",
            "aw_type": 0,
            "aw_uniqueid": "string",
            "by_order": 0,
            "create_time": "2020-08-18 11:36:49",
            "create_time_stamp": 0,
            "create_time_string": "string",
            "create_user": "zhangsan",
            "create_user_id": "string",
            "custom_aw_libs": [
              {
                "awInsId": "string",
                "create_time": "2020-08-18 11:36:49",
                "create_time_stamp": 0,
                "create_time_string": "string",
                "create_user": "zhangsan",
                "current_size": 0,
                "filePath": "string",
                "id": "14771d9123bc4188bf1a70913ab2cbff",
                "name": "string",
                "originName": "string",
                "projectId": "string",
                "region": "string",
                "testcase_id": "string",
                "update_time": "2020-08-18 11:36:49",
                "update_time_stamp": 0,
                "update_time_string": "string",
                "update_user": "lisi"
              }
            ],
            "delete_time": "2020-08-18 11:36:49",
            "delete_user": "lisi",
            "description": "string",
            "dft_check_point_list": [
              {
                "comparison": "string",
                "description": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "property": "string",
                "value": "string"
              }
            ],
            "dft_custom_header": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "dft_retry_interval": "string",
            "dft_retry_times": "string",
            "dft_variable_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "extra_info": {},
            "group_name": "string",
            "has_code": 0,
            "id": "14771d9123bc4188bf1a70913ab2cbff",
            "import_package": [
              {}
            ],
            "interface_label": "string",
            "is_favorite": 0,
            "keyword_variable_value": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "method": "string",
            "name": "string",
            "nameView": "string",
            "origin_project": "string",
            "output_param_list": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_type_and_dft_value": [
              {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "basic_value_list": [
                  {
                    "value": "string",
                    "value_range": "string"
                  }
                ],
                "custom_body": "string",
                "defaultValue": "string",
                "description": "string",
                "disabled": true,
                "drop_down_value": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "in_type": 0,
                "isChecked": true,
                "is_big_field": true,
                "is_body_custom": 0,
                "is_contract_param": 0,
                "is_sensitive": true,
                "item": {
                  "basic_value": {
                    "value": "string",
                    "value_range": "string"
                  },
                  "defaultValue": "string",
                  "enum_type": "string",
                  "enum_type_selected": "string",
                  "format": "string",
                  "is_big_field": true,
                  "maxItems": 0,
                  "maxLength": 0,
                  "maximum": {},
                  "minItems": 0,
                  "minLength": 0,
                  "minimum": {},
                  "pattern": "string",
                  "type": "string",
                  "validate_rule": {
                    "dependent_info": [
                      {
                        "conditionIndex": 0,
                        "conditionMap": {
                          "{*}": [
                            {}
                          ]
                        },
                        "depParamMap": {
                          "{*}": {
                            "compareValue": "string",
                            "comparison": "string",
                            "condition": true,
                            "inValidValues": [
                              {}
                            ],
                            "name": "string",
                            "nullInfo": "string",
                            "relationMap": {
                              "{*}": "value"
                            },
                            "relationNum": 0,
                            "values": [
                              {}
                            ]
                          }
                        },
                        "statementIndex": 0
                      }
                    ],
                    "enabled": true,
                    "is_configDep": true,
                    "is_dependent": true,
                    "message": "string",
                    "result": "string",
                    "special_char": "string",
                    "special_char_valid": "string",
                    "x_example": "string"
                  },
                  "value_type": 0,
                  "xChoiceValue": "string"
                },
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "mock": {
                  "mock_id": "string",
                  "mock_switch": true,
                  "mock_url": "string"
                },
                "name": "string",
                "pattern": "string",
                "required": true,
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              }
            ],
            "project_id": "string",
            "protocol_type": "string",
            "public_aw_lib": {
              "create_time": "2020-08-18 11:36:49",
              "create_time_stamp": 0,
              "create_time_string": "string",
              "create_user": "zhangsan",
              "document_link": "string",
              "id": "14771d9123bc4188bf1a70913ab2cbff",
              "name": "string",
              "net_area": [
                {}
              ],
              "obs_temp_url": "string",
              "product_line": "string",
              "repo_branch": "string",
              "repo_lib_path": "string",
              "repo_password": "string",
              "repo_private_key": "string",
              "repo_url": "string",
              "repo_username": "string",
              "update_time": "2020-08-18 11:36:49",
              "update_time_stamp": 0,
              "update_time_string": "string",
              "update_user": "lisi"
            },
            "public_aw_lib_id": "string",
            "region": "string",
            "return_type": "string",
            "root_id": "string",
            "source": "string",
            "special_type": 0,
            "tmssCaseNumber": "string",
            "tmss_case_id": "string",
            "update_time": "2020-08-18 11:36:49",
            "update_time_stamp": 0,
            "update_time_string": "string",
            "update_user": "lisi",
            "warningMsg": "string",
            "yamlName": "string"
          },
          "body_param_type": "string",
          "by_order": 0,
          "changeSign": 0,
          "check_point_list": [
            {
              "comparison": "string",
              "description": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "property": "string",
              "value": "string"
            }
          ],
          "condition_statement": "string",
          "condition_type": 0,
          "create_time": "2020-08-18 11:36:49",
          "create_time_stamp": 0,
          "create_time_string": "string",
          "create_user": "zhangsan",
          "custom_header": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "description": "string",
          "error_info": {
            "error_content": "string",
            "error_index": "string",
            "error_point": "string",
            "high_light": true
          },
          "extra_info": {
            "childImportPackage": [
              {}
            ],
            "document_link": "string",
            "http_method": "string",
            "http_url": "string",
            "importPackage": [
              {}
            ],
            "mock": {
              "mock_id": "string",
              "mock_switch": true,
              "mock_url": "string"
            },
            "outputParam": [
              {
                "by_order": 0,
                "currentPermission": "string",
                "description": "string",
                "dynamicParam": "string",
                "dynamicParamFlag": true,
                "functionParams": "string",
                "function_arg": "string",
                "function_type": "REGEX",
                "isSensitiveInfo": true,
                "isSensitiveModified": true,
                "is_out_put": true,
                "name": "string",
                "node_id": "string",
                "node_type": 0,
                "oldName": "string",
                "parent_node_id": "string",
                "property": "string",
                "regex": "string",
                "sensitiveInfoSetterTime": "string",
                "sensitiveInfoSetterUser": "string",
                "type": "string",
                "variableType": 0
              }
            ],
            "param_dependent": "string",
            "summary": "string"
          },
          "from_outside": 0,
          "hasLevel": 0,
          "header_array": [
            {}
          ],
          "his_script": "string",
          "id": "14771d9123bc4188bf1a70913ab2cbff",
          "is_basic": 0,
          "is_contract_aw": 0,
          "is_disabled": 0,
          "is_sectest_aw": 0,
          "level": 0,
          "name": "string",
          "param_dependent": "string",
          "param_dependent_enabled": 0,
          "param_type_and_value": [
            {
              "basic_value": {
                "value": "string",
                "value_range": "string"
              },
              "basic_value_list": [
                {
                  "value": "string",
                  "value_range": "string"
                }
              ],
              "custom_body": "string",
              "defaultValue": "string",
              "description": "string",
              "disabled": true,
              "drop_down_value": "string",
              "enum_type": "string",
              "enum_type_selected": "string",
              "format": "string",
              "in_type": 0,
              "isChecked": true,
              "is_big_field": true,
              "is_body_custom": 0,
              "is_contract_param": 0,
              "is_sensitive": true,
              "item": {
                "basic_value": {
                  "value": "string",
                  "value_range": "string"
                },
                "defaultValue": "string",
                "enum_type": "string",
                "enum_type_selected": "string",
                "format": "string",
                "is_big_field": true,
                "maxItems": 0,
                "maxLength": 0,
                "maximum": {},
                "minItems": 0,
                "minLength": 0,
                "minimum": {},
                "pattern": "string",
                "type": "string",
                "validate_rule": {
                  "dependent_info": [
                    {
                      "conditionIndex": 0,
                      "conditionMap": {
                        "{*}": [
                          {}
                        ]
                      },
                      "depParamMap": {
                        "{*}": {
                          "compareValue": "string",
                          "comparison": "string",
                          "condition": true,
                          "inValidValues": [
                            {}
                          ],
                          "name": "string",
                          "nullInfo": "string",
                          "relationMap": {
                            "{*}": "value"
                          },
                          "relationNum": 0,
                          "values": [
                            {}
                          ]
                        }
                      },
                      "statementIndex": 0
                    }
                  ],
                  "enabled": true,
                  "is_configDep": true,
                  "is_dependent": true,
                  "message": "string",
                  "result": "string",
                  "special_char": "string",
                  "special_char_valid": "string",
                  "x_example": "string"
                },
                "value_type": 0,
                "xChoiceValue": "string"
              },
              "maxItems": 0,
              "maxLength": 0,
              "maximum": {},
              "minItems": 0,
              "minLength": 0,
              "minimum": {},
              "mock": {
                "mock_id": "string",
                "mock_switch": true,
                "mock_url": "string"
              },
              "name": "string",
              "pattern": "string",
              "required": true,
              "type": "string",
              "validate_rule": {
                "dependent_info": [
                  {
                    "conditionIndex": 0,
                    "conditionMap": {
                      "{*}": [
                        {}
                      ]
                    },
                    "depParamMap": {
                      "{*}": {
                        "compareValue": "string",
                        "comparison": "string",
                        "condition": true,
                        "inValidValues": [
                          {}
                        ],
                        "name": "string",
                        "nullInfo": "string",
                        "relationMap": {
                          "{*}": "value"
                        },
                        "relationNum": 0,
                        "values": [
                          {}
                        ]
                      }
                    },
                    "statementIndex": 0
                  }
                ],
                "enabled": true,
                "is_configDep": true,
                "is_dependent": true,
                "message": "string",
                "result": "string",
                "special_char": "string",
                "special_char_valid": "string",
                "x_example": "string"
              },
              "value_type": 0,
              "xChoiceValue": "string"
            }
          ],
          "projectId": "string",
          "region": "string",
          "relation": "string",
          "relation_id": "string",
          "relation_type": 0,
          "retry_interval": "string",
          "retry_times": "string",
          "scriptName": "string",
          "service_and_stage": "string",
          "special_type": 0,
          "update_time": "2020-08-18 11:36:49",
          "update_time_stamp": 0,
          "update_time_string": "string",
          "update_user": "lisi",
          "user_id": "string",
          "variable_list": [
            {
              "by_order": 0,
              "currentPermission": "string",
              "description": "string",
              "dynamicParam": "string",
              "dynamicParamFlag": true,
              "functionParams": "string",
              "function_arg": "string",
              "function_type": "REGEX",
              "isSensitiveInfo": true,
              "isSensitiveModified": true,
              "is_out_put": true,
              "name": "string",
              "node_id": "string",
              "node_type": 0,
              "oldName": "string",
              "parent_node_id": "string",
              "property": "string",
              "regex": "string",
              "sensitiveInfoSetterTime": "string",
              "sensitiveInfoSetterUser": "string",
              "type": "string",
              "variableType": 0
            }
          ]
        }
      ]
    },
    "case_type": 0,
    "case_variable_list": [
      {
        "by_order": 0,
        "currentPermission": "string",
        "description": "string",
        "dynamicParam": "string",
        "dynamicParamFlag": true,
        "functionParams": "string",
        "function_arg": "string",
        "function_type": "REGEX",
        "isSensitiveInfo": true,
        "isSensitiveModified": true,
        "is_out_put": true,
        "name": "string",
        "node_id": "string",
        "node_type": 0,
        "oldName": "string",
        "parent_node_id": "string",
        "property": "string",
        "regex": "string",
        "sensitiveInfoSetterTime": "string",
        "sensitiveInfoSetterUser": "string",
        "type": "string",
        "variableType": 0
      }
    ],
    "demoFlag": "string",
    "errorStep": [
      {}
    ],
    "id": "string",
    "import_info_list": [
      {}
    ],
    "isKeyWord": 0,
    "isSync": true,
    "issueId": "string",
    "name": "string",
    "old_tmss_case_uri": "string",
    "old_tmss_case_uri_list": [
      {}
    ],
    "package_name": "string",
    "planId": "string",
    "project_id": "string",
    "releaseDev": "string",
    "script_name": "string",
    "script_path": "string",
    "source": "string",
    "sourceWay": "string",
    "src_tmss_case_uri": "string",
    "tmss_case_uri": "string",
    "tmss_feature_uri": "string",
    "tmss_property": {
      "activity_id": "string",
      "applied_product": "string",
      "author": "string",
      "auto_type": "string",
      "cataId": "string",
      "creation_date": "string",
      "custom_field_1": "string",
      "custom_field_10": "string",
      "custom_field_11": "string",
      "custom_field_12": "string",
      "custom_field_13": "string",
      "custom_field_14": "string",
      "custom_field_15": "string",
      "custom_field_16": "string",
      "custom_field_17": "string",
      "custom_field_18": "string",
      "custom_field_19": "string",
      "custom_field_2": "string",
      "custom_field_20": "string",
      "custom_field_21": "string",
      "custom_field_22": "string",
      "custom_field_23": "string",
      "custom_field_24": "string",
      "custom_field_25": "string",
      "custom_field_3": "string",
      "custom_field_4": "string",
      "custom_field_5": "string",
      "custom_field_6": "string",
      "custom_field_7": "string",
      "custom_field_8": "string",
      "custom_field_9": "string",
      "description": "string",
      "dr_relationid": "string",
      "env_type": "string",
      "exe_platform": "string",
      "expect_output": "string",
      "feature_path": "string",
      "isKeyWord": 0,
      "is_contract_testcase": "string",
      "is_paraValidator_testcase": "string",
      "labelId": [
        {}
      ],
      "last_modified": "string",
      "last_modifier": "string",
      "last_result": "string",
      "level": 0,
      "market": "string",
      "moduleId": "string",
      "name": "string",
      "networkScriptName": "string",
      "node_name": "string",
      "number": "string",
      "originUri": "string",
      "owner": "string",
      "ownerId": "string",
      "preparation": "string",
      "releaseDev": "string",
      "releaseId": "string",
      "remark": "string",
      "stage": "string",
      "steps": [
        {
          "expectResult": "string",
          "testStep": "string"
        }
      ],
      "svnScriptPath": "string",
      "tags": "string",
      "test_feature": "string",
      "test_step": "string",
      "test_type": 0,
      "uri": "string"
    },
    "type": "string",
    "variableGroupId": "string"
  },
  "path": {
    "project_id": "value",
    "tmss_case_uri": "value"
  },
  "query": {
    "turn_on_awmapping": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateTestCaseAndScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": \"success\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
