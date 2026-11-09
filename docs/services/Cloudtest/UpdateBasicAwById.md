# UpdateBasicAwById

修改关键字信息接口

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/basic-aw/{{aw_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --aw_id
    required    string    path    AW的ID
  --description
    optional    string    body    描述
  --dft_check_point_list.[N].comparison
    optional    string    body    运算符
  --dft_check_point_list.[N].description
    optional    string    body    描述信息
  --dft_check_point_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --dft_check_point_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --dft_check_point_list.[N].property
    optional    string    body    属性名称
  --dft_check_point_list.[N].value
    optional    string    body    值
  --dft_custom_header.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --dft_custom_header.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --dft_custom_header.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --dft_custom_header.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --dft_custom_header.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --dft_custom_header.[N].defaultValue
    optional    string    body    默认值
  --dft_custom_header.[N].description
    optional    string    body    aw参数描述
  --dft_custom_header.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --dft_custom_header.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --dft_custom_header.[N].enum_type
    optional    string    body    枚举类型
  --dft_custom_header.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --dft_custom_header.[N].format
    optional    string    body    num和String有效
  --dft_custom_header.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --dft_custom_header.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --dft_custom_header.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --dft_custom_header.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --dft_custom_header.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --dft_custom_header.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --dft_custom_header.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --dft_custom_header.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --dft_custom_header.[N].item.defaultValue
    optional    string    body    默认值
  --dft_custom_header.[N].item.enum_type
    optional    string    body    枚举类型
  --dft_custom_header.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --dft_custom_header.[N].item.format
    optional    string    body    num和String有效
  --dft_custom_header.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --dft_custom_header.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --dft_custom_header.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --dft_custom_header.[N].item.maximum
    optional    object    body    -
  --dft_custom_header.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --dft_custom_header.[N].item.minLength
    optional    integer    body    String类型最小长度
  --dft_custom_header.[N].item.minimum
    optional    object    body    -
  --dft_custom_header.[N].item.pattern
    optional    string    body    num和String有效
  --dft_custom_header.[N].item.type
    optional    string    body    参数类型
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --dft_custom_header.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --dft_custom_header.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --dft_custom_header.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --dft_custom_header.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --dft_custom_header.[N].item.validate_rule.message
    optional    string    body    消息
  --dft_custom_header.[N].item.validate_rule.result
    optional    string    body    结果
  --dft_custom_header.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --dft_custom_header.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --dft_custom_header.[N].item.validate_rule.x_example
    optional    string    body    示例
  --dft_custom_header.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --dft_custom_header.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --dft_custom_header.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --dft_custom_header.[N].maxLength
    optional    integer    body    String类型最大长度
  --dft_custom_header.[N].maximum
    optional    object    body    -
  --dft_custom_header.[N].minItems
    optional    integer    body    Array类型最小元素数
  --dft_custom_header.[N].minLength
    optional    integer    body    String类型最小长度
  --dft_custom_header.[N].minimum
    optional    object    body    -
  --dft_custom_header.[N].mock.mock_id
    optional    string    body    mock id
  --dft_custom_header.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --dft_custom_header.[N].mock.mock_url
    optional    string    body    mock url
  --dft_custom_header.[N].name
    optional    string    body    参数名
  --dft_custom_header.[N].pattern
    optional    string    body    num和String有效
  --dft_custom_header.[N].required
    optional    boolean    body    是否必需参数
  --dft_custom_header.[N].type
    optional    string    body    参数类型
  --dft_custom_header.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --dft_custom_header.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --dft_custom_header.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --dft_custom_header.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --dft_custom_header.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --dft_custom_header.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --dft_custom_header.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --dft_custom_header.[N].validate_rule.message
    optional    string    body    消息
  --dft_custom_header.[N].validate_rule.result
    optional    string    body    结果
  --dft_custom_header.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --dft_custom_header.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --dft_custom_header.[N].validate_rule.x_example
    optional    string    body    示例
  --dft_custom_header.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --dft_custom_header.[N].xChoiceValue
    optional    string    body    choice选择关系
  --dft_retry_interval
    optional    string    body    重试间隔时间 (ms) 为空表示不等待(目前内部使用)
  --dft_retry_times
    optional    string    body    重试次数(目前内部使用)
  --dft_variable_list.[N].by_order
    optional    integer    body    节点顺序
  --dft_variable_list.[N].currentPermission
    optional    string    body    当前人员权限
  --dft_variable_list.[N].description
    optional    string    body    参数描述
  --dft_variable_list.[N].dynamicParam
    optional    string    body    动态参数名称
  --dft_variable_list.[N].dynamicParamFlag
    optional    boolean    body    动态参数标志,默认为false:true代表动态参数；false代表非动态参数
  --dft_variable_list.[N].functionParams
    optional    string    body    变量参数（[]:空参、[a]:一参，[a,b]:两参）
  --dft_variable_list.[N].function_arg
    optional    string    body    响应提取时要使用什么方法处理参数
  --dft_variable_list.[N].function_type
    optional    string    body    响应提取时要使用什么方法处理参数
  --dft_variable_list.[N].isSensitiveInfo
    optional    boolean    body    是否是敏感字段
  --dft_variable_list.[N].isSensitiveModified
    optional    boolean    body    敏感字段是否被修改，不敏感字段不关注此值
  --dft_variable_list.[N].is_out_put
    optional    boolean    body    是否是组合aw的输出参数，只有组合aw下awInstance的aw变量有该字段
  --dft_variable_list.[N].name
    optional    string    body    参数名称
  --dft_variable_list.[N].node_id
    optional    string    body    节点id
  --dft_variable_list.[N].node_type
    optional    integer    body    0/null-变量节点;1-目录节点
  --dft_variable_list.[N].oldName
    optional    string    body    旧名称
  --dft_variable_list.[N].parent_node_id
    optional    string    body    父节点id
  --dft_variable_list.[N].property
    optional    string    body    属性
  --dft_variable_list.[N].regex
    optional    string    body    内置函数枚举
  --dft_variable_list.[N].sensitiveInfoSetterTime
    optional    string    body    敏感参数设置时间
  --dft_variable_list.[N].sensitiveInfoSetterUser
    optional    string    body    敏感参数设置者名称
  --dft_variable_list.[N].type
    optional    string    body    类型
  --dft_variable_list.[N].variableType
    optional    integer    body    变量类型（0：text，10-16：7个内置函数）
  --name
    optional    string    body    名称
  --param_type_and_dft_value.[N].basic_value.value
    optional    string    body    参数默认值，用例有效
  --param_type_and_dft_value.[N].basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --param_type_and_dft_value.[N].basic_value_list.[N].value
    optional    string    body    参数默认值，用例有效
  --param_type_and_dft_value.[N].basic_value_list.[N].value_range
    optional    string    body    参数值范围，逻辑用例有效
  --param_type_and_dft_value.[N].custom_body
    optional    string    body    自定义requestBody内容,inType为2且isBodyCustom为1时有效
  --param_type_and_dft_value.[N].defaultValue
    optional    string    body    默认值
  --param_type_and_dft_value.[N].description
    optional    string    body    aw参数描述
  --param_type_and_dft_value.[N].disabled
    optional    boolean    body    是否禁用 只有非必需参数才能被禁用
  --param_type_and_dft_value.[N].drop_down_value
    optional    string    body    用于存储下拉菜单的值
  --param_type_and_dft_value.[N].enum_type
    optional    string    body    枚举类型
  --param_type_and_dft_value.[N].enum_type_selected
    optional    string    body    当前选中的枚举类型
  --param_type_and_dft_value.[N].format
    optional    string    body    num和String有效
  --param_type_and_dft_value.[N].in_type
    optional    integer    body    rest接口输入参数类型 0-query 1-path 2-body 3-header 4-formdata 5-config
  --param_type_and_dft_value.[N].isChecked
    optional    boolean    body    是否是被选中参数
  --param_type_and_dft_value.[N].is_big_field
    optional    boolean    body    是否是大字段参数
  --param_type_and_dft_value.[N].is_body_custom
    optional    integer    body    requestBody是否自定义，inType为2时有效。0-非自定义，用原有逻辑；1-自定义body,requestBody直接使用字段customBody
  --param_type_and_dft_value.[N].is_contract_param
    optional    integer    body    是否是契约AW 0-否；1-yes
  --param_type_and_dft_value.[N].is_sensitive
    optional    boolean    body    是否敏感参数，0  是，  1 不是
  --param_type_and_dft_value.[N].item.basic_value.value
    optional    string    body    参数默认值，用例有效
  --param_type_and_dft_value.[N].item.basic_value.value_range
    optional    string    body    参数值范围，逻辑用例有效
  --param_type_and_dft_value.[N].item.defaultValue
    optional    string    body    默认值
  --param_type_and_dft_value.[N].item.enum_type
    optional    string    body    枚举类型
  --param_type_and_dft_value.[N].item.enum_type_selected
    optional    string    body    当前选中的枚举类型
  --param_type_and_dft_value.[N].item.format
    optional    string    body    num和String有效
  --param_type_and_dft_value.[N].item.is_big_field
    optional    boolean    body    是否是大字段参数
  --param_type_and_dft_value.[N].item.maxItems
    optional    integer    body    Array类型最大元素数
  --param_type_and_dft_value.[N].item.maxLength
    optional    integer    body    String类型最大长度
  --param_type_and_dft_value.[N].item.maximum
    optional    object    body    -
  --param_type_and_dft_value.[N].item.minItems
    optional    integer    body    Array类型最小元素数
  --param_type_and_dft_value.[N].item.minLength
    optional    integer    body    String类型最小长度
  --param_type_and_dft_value.[N].item.minimum
    optional    object    body    -
  --param_type_and_dft_value.[N].item.pattern
    optional    string    body    num和String有效
  --param_type_and_dft_value.[N].item.type
    optional    string    body    参数类型
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --param_type_and_dft_value.[N].item.validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --param_type_and_dft_value.[N].item.validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --param_type_and_dft_value.[N].item.validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --param_type_and_dft_value.[N].item.validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --param_type_and_dft_value.[N].item.validate_rule.message
    optional    string    body    消息
  --param_type_and_dft_value.[N].item.validate_rule.result
    optional    string    body    结果
  --param_type_and_dft_value.[N].item.validate_rule.special_char
    optional    string    body    特殊字符
  --param_type_and_dft_value.[N].item.validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --param_type_and_dft_value.[N].item.validate_rule.x_example
    optional    string    body    示例
  --param_type_and_dft_value.[N].item.value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --param_type_and_dft_value.[N].item.xChoiceValue
    optional    string    body    choice选择关系
  --param_type_and_dft_value.[N].maxItems
    optional    integer    body    Array类型最大元素数
  --param_type_and_dft_value.[N].maxLength
    optional    integer    body    String类型最大长度
  --param_type_and_dft_value.[N].maximum
    optional    object    body    -
  --param_type_and_dft_value.[N].minItems
    optional    integer    body    Array类型最小元素数
  --param_type_and_dft_value.[N].minLength
    optional    integer    body    String类型最小长度
  --param_type_and_dft_value.[N].minimum
    optional    object    body    -
  --param_type_and_dft_value.[N].mock.mock_id
    optional    string    body    mock id
  --param_type_and_dft_value.[N].mock.mock_switch
    optional    boolean    body    mock开关
  --param_type_and_dft_value.[N].mock.mock_url
    optional    string    body    mock url
  --param_type_and_dft_value.[N].name
    optional    string    body    参数名
  --param_type_and_dft_value.[N].pattern
    optional    string    body    num和String有效
  --param_type_and_dft_value.[N].required
    optional    boolean    body    是否必需参数
  --param_type_and_dft_value.[N].type
    optional    string    body    参数类型
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionIndex
    optional    integer    body    条件索引，用于标识当前处理的是哪个条件
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].conditionMap.{*}.[N]
    optional    array<string>    body    条件映射，键为整数，值为字符串列表，用于存储各个条件的信息
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.compareValue
    optional    string    body    比较值
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.comparison
    optional    string    body    比较
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.condition
    optional    boolean    body    条件
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.inValidValues.[N]
    optional    array<string>    body    无效值列表
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.name
    optional    string    body    名称
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.nullInfo
    optional    string    body    空值信息
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationMap.{*}
    optional    string    body    关系映射，key为整数，value为字符串
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.relationNum
    optional    integer    body    关系数量
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].depParamMap.{*}.values.[N]
    optional    array<string>    body    值列表
  --param_type_and_dft_value.[N].validate_rule.dependent_info.[N].statementIndex
    optional    integer    body    声明索引，用于标识当前处理的是哪个声明
  --param_type_and_dft_value.[N].validate_rule.enabled
    optional    boolean    body    是否启用的标识符
  --param_type_and_dft_value.[N].validate_rule.is_configDep
    optional    boolean    body    配置依赖的标识符
  --param_type_and_dft_value.[N].validate_rule.is_dependent
    optional    boolean    body    是否依赖的标识符
  --param_type_and_dft_value.[N].validate_rule.message
    optional    string    body    消息
  --param_type_and_dft_value.[N].validate_rule.result
    optional    string    body    结果
  --param_type_and_dft_value.[N].validate_rule.special_char
    optional    string    body    特殊字符
  --param_type_and_dft_value.[N].validate_rule.special_char_valid
    optional    string    body    特殊字符的有效性
  --param_type_and_dft_value.[N].validate_rule.x_example
    optional    string    body    示例
  --param_type_and_dft_value.[N].value_type
    optional    integer    body    参数值类型 0-基本类型，type字段为String,Integer等基本类型 1-基本类型数组,type字段为List<String>,List<Integer>等基本类型List 2-结构体，type字段为除了基本类型以外的结构体 3-结构体数组，type字段为List<结构体> 5-前端枚举类型
  --param_type_and_dft_value.[N].xChoiceValue
    optional    string    body    choice选择关系
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateBasicAwById --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateBasicAwById --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    "name": "string",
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
    ]
  },
  "path": {
    "aw_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateBasicAwById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  error.code
    string    错误码
  error.reason
    string    错误原因
  reason
    string    失败原因
  result
    object    结果
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": \"success\",\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
