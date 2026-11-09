# BatchUpdateIpdIssues

批量更新工作项，单次最多支持50个工作项。


- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/ipdprojectservice/projects/{{project_id}}/issues/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id.[N]
    required    array<string>    body    **参数解释**：
    需要更新的工作项ID数组，可通过[高级查询工作项](ListIssuesV4.xml)接口获取，响应消息体中的**id**字段的值就是工作项ID。
    **约束限制**：
    18~19位的数字字符串(工作项的**id**字段对应的字符串)。
  --attribute.analyse_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.analyse_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.analyse_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.assigned_cc.[N].id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.assigned_cc.[N].name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.assigned_cc.[N].nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.assignee.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.assignee.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.assignee.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.baseline
    optional    string    body    **参数解释**：
    工作项基线状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - null：未基线
    - baselined：已基线
    - baseline-reviewing：基线评审中
    **默认取值**：
    不涉及。
  --attribute.business_domain
    optional    string    body    **参数解释**：
    领域字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    - software
    - soft-hardware
    - hardware
    - 性能
    - 功能
    - 运维
    - 运营
    - 用户体验
    - 隐私保护
    - 合规
    - 韧性(可靠性/可用性)
    - 韧性(危险检测与相应恢复)
    - 透明
    - 无害
    - 安全
    - API
    - 成本
    - 可维护性
    - 其他DFX
    - 可用性
    - others
    **默认取值**：
    不涉及。
  --attribute.category
    optional    string    body    **参数解释**：
    工作项类型编码。编辑工作项时，此字段必填、值为当前工作项正确的工作项类型，但不会更新此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持多种工作项类型，使用英文逗号分隔。
    - 系统设备类项目：RR、SF、IR、SR、AR、Task、Bug
    - 独立软件类项目：RR、SF、IR、US、Task、Bug
    - 云服务类项目：RR、Epic、FE、US、Task、Bug
    **默认取值**：
    不涉及。
  --attribute.checking_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.checking_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.checking_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.close_type
    optional    string    body    **参数解释**：
    关闭类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - problem_solved：问题解决关闭
    - problem_to_requirement：问题转需求关闭
    - duplicate_problem：重复问题关闭
    - not_a_problem：非问题关闭
    **默认取值**：
    不涉及。
  --attribute.custom_fields.[N].code
    optional    string    body    工作项字段code值
  --attribute.custom_fields.[N].value
    optional    string    body    工作项自定义字段值，为多选时用英文逗号分隔
  --attribute.delivered_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.delivered_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.delivered_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.description
    optional    string    body    **参数解释**：
    工作项描述字段，可通过[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**description**字段的值就是工作项描述字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~500000个字符。
    **默认取值**：
    不涉及。
  --attribute.develop_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.develop_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.develop_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.doing_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.doing_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.doing_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.expect_delivery_time
    optional    string    body    **参数解释**：
    期望完成时间。工作项的预期交付日期，用于跟踪工作项是否按期完成。
    **约束限制**：
    不涉及。
    **取值范围**：
    11~19个字符的时间戳字符串，单位为毫秒（ms）。
    **默认取值**：
    不涉及。
  --attribute.expected_repair_date
    optional    string    body    **参数解释**：
    期望修复时间。预设字段中，仅Bug有此字段，unix时间戳，单位：毫秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    11~19个字符。
    **默认取值**：
    不涉及。
  --attribute.feature_set
    optional    string    body    **参数解释**：
    特性集ID，可以通过[查询特性集](ShowBaselineSnapshots.xml)接口获取，响应消息体中的**id**字段的值就是特性集ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
  --attribute.fixed_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.fixed_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.fixed_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.found_iteration
    optional    string    body    **参数解释**：
    缺陷发现迭代计划ID，预设字段中，仅Bug有此字段。通过[发布/迭代计划列表查询](ListPlan.xml)接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的**id**字段就是迭代计划的ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
  --attribute.found_pi
    optional    string    body    **参数解释**：
    缺陷发现发布计划ID，预设字段中，仅Bug有此字段。通过[发布/迭代计划列表查询](ListPlan.xml)接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的**id**字段就是迭代计划的ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
  --attribute.function_scene
    optional    string    body    **参数解释**：
    功能场景。SF/FE类型工作项的功能应用场景描述，用于说明特性的使用场景和用户故事。
    **约束限制**：
    仅对SF/FE类型工作项生效，其他类型忽略此字段。
    **取值范围**：
    0~512个字符。
    **默认取值**：
    不涉及。
  --attribute.ir2feature
    optional    string    body    **参数解释**：
    IR和SF的关联字段。
    **约束限制**：
    IR可以填写该字段。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.ir2rr
    optional    string    body    **参数解释**：
    IR关联的RR ID，可以通过[查询工作项列表](ListIpdProjectIssues.xml)或者[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**id**字段的值就是工作项ID。
    **约束限制**：
    多个关联项ID使用英文逗号分隔。
    **取值范围**：
    0~1024个字符。
    **默认取值**：
    不涉及。
  --attribute.labels.[N].category_types.[N]
    optional    array<string>    body    标签所属工作项类型编码。
  --attribute.labels.[N].color
    optional    string    body    标签颜色RGB。 0~16个字符。
  --attribute.labels.[N].id
    optional    string    body    标签ID，可通过查询标签列表接口获取，响应消息体中的id字段的值就是标签ID。
  --attribute.labels.[N].label_type
    optional    string    body    标签所属工作项类型，对应工作项的type字段，枚举类型。
  --attribute.labels.[N].title
    optional    string    body    标签标题。 1~30个字符。
  --attribute.link
    optional    string    body    **参数解释**：
    工作项关联项ID。
    **约束限制**：
    多个关联项用英文逗号分隔，同一工作项最多支持50个关联项。
    **取值范围**：
    0~2048个字符。
    **默认取值**：
    不涉及。
  --attribute.need_break
    optional    string    body    **参数解释**：
    工作项是否需要分解。
    **约束限制**：
    仅可以分解的工作项类型有此字段。
    **取值范围**：
    - yes：需要分解
    - no：不需要分解
    **默认取值**：
    不涉及。
  --attribute.no_break_reason
    optional    string    body    **参数解释**：
    无需分解原因。
    **约束限制**：
    need_break字段值为“no”时有此字段。
    **取值范围**：
    0~512个字符。
    **默认取值**：
    不涉及。
  --attribute.parent_id
    optional    string    body    **参数解释**：
    父工作项ID，可通过[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**parent_id**字段的值就是父工作项ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
  --attribute.plan_end_date
    optional    string    body    **参数解释**：
    工作项计划结束日期，unix时间戳，单位：毫秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.plan_iteration
    optional    string    body    **参数解释**：
    工作项完成的迭代计划ID，在Bug中为修复迭代计划ID。通过[发布/迭代计划列表查询](ListPlan.xml)接口查询计划列表，返回参数中PlanVO里面的category=Iteration的对象的**id**字段就是迭代计划的ID。
    **约束限制**：
    18~19个字符的数字字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.plan_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.plan_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.plan_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.plan_pi
    optional    string    body    **参数解释**：
    工作项发布计划ID。通过[发布/迭代计划列表查询](ListPlan.xml)接口查询计划列表，返回参数中PlanVO里面的category=PI的对象的**id**字段就是迭代计划的ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
  --attribute.plan_start_date
    optional    string    body    **参数解释**：
    计划开始时间。工作项的计划启动日期，用于项目进度管理和排期。
    **约束限制**：
    不涉及。
    **取值范围**：
    11~19个字符的时间戳字符串，单位为毫秒（ms）。
    **默认取值**：
    不涉及。
  --attribute.plan_test_end_date
    optional    string    body    **参数解释**：
    计划测试结束时间。Bug类型工作项的计划测试完成日期，用于跟踪Bug修复后的测试进度。
    **约束限制**：
    仅对Bug类型工作项生效，非Bug类型忽略此字段。
    **取值范围**：
    11~19个字符的时间戳字符串，单位为毫秒（ms）。
    **默认取值**：
    不涉及。
  --attribute.priority
    optional    string    body    **参数解释**：
    工作项优先级，部分工作项有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 低：低优先级。
    - 中：中优先级。
    - 高：高优先级。
    **默认取值**：
    不涉及。
  --attribute.processing_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.processing_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.processing_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.promised
    optional    string    body    **参数解释**：
    是否承诺。RR（原始需求）类型工作项的承诺状态标识，用于标记需求是否已承诺交付。
    **约束限制**：
    仅对RR类型工作项生效，非RR类型忽略此字段。
    **取值范围**：
    - yes：已承诺
    - no：未承诺
    **默认取值**：
    不涉及。
  --attribute.reason_analysis
    optional    string    body    **参数解释**：
    分析原因。
    **约束限制**：
    预设字段中，仅Bug有此字段。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.recipient.[N].id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.recipient.[N].name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.recipient.[N].nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.related_network_security
    optional    string    body    **参数解释**：
    是否涉及网络安全。
    **约束限制**：
    预设字段中，仅研发需求类型的工作项有此字段。
    **取值范围**：
    - yes：涉及网络安全。
    - no：不涉及网络安全。
    **默认取值**：
    不涉及。
  --attribute.repair_solution
    optional    string    body    **参数解释**：
    修复方案。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.researchanddevelop_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.researchanddevelop_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.researchanddevelop_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.security_level
    optional    string    body    **参数解释**：
    密级。低密级权限者不能访问高密级的工作项。可以通过[查询字段列表](ListIpdProjectFields.xml)接口获取，响应消息体中密级的**option**字段的值就是密级字段的可选值。
    **约束限制**：
    仅在涉密环境（SM）下存在此字段，非涉密环境下无此字段。涉密环境下必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.severity
    optional    string    body    **参数解释**：
    严重程度。Bug类型工作项的严重级别，用于评估Bug的影响范围和修复优先级。
    **约束限制**：
    仅对Bug类型工作项生效，非Bug类型忽略此字段。
    **取值范围**：
    - 致命：系统崩溃、数据丢失等严重影响
    - 严重：主要功能无法使用
    - 一般：次要功能异常，有替代方案
    - 提示：界面优化、建议性问题
    **默认取值**：
    不涉及。
  --attribute.status
    optional    string    body    **参数解释**：
    工作项状态code。可通过[查询工作项状态](ListIssueStatues.xml)接口获取，响应消息体中的**code**字段的值就是工作项状态code。
    **约束限制**：
    不涉及。
    **取值范围**：
    2~32个字符。
    **默认取值**：
    不涉及。
  --attribute.submitted_by.[N].id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.submitted_by.[N].name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.submitted_by.[N].nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.sys_activation_reason
    optional    string    body    **参数解释**：
    激活原因。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.sys_no_develop_reason
    optional    string    body    **参数解释**：
    无需研发原因。RR（原始需求）类型工作项不需要进行研发的原因说明。
    **约束限制**：
    仅对RR类型工作项生效，非RR类型忽略此字段。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.sys_no_repair_reason
    optional    string    body    **参数解释**：
    无需修复原因。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.sys_return_reason
    optional    string    body    **参数解释**：
    退回原因。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.test_failures_times
    optional    integer    body    **参数解释**：
    回归不通过次数。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~999999。
    **默认取值**：
    不涉及。
  --attribute.test_owner.id
    optional    string    body    **参数解释**：
    用户ID，可通过[查询项目成员列表](ListProjectUsers.xml)接口获取，响应消息体中的**id**字段的值就是用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.test_owner.name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    当**id**属性有值时，优先使用**id**和项目成员进行匹配，匹配失败再按**name**匹配。
    **取值范围**：
    2~64个字符。
    **默认取值**：
    不涉及。
  --attribute.test_owner.nick_name
    optional    string    body    **参数解释**：
    用户昵称。
    **约束限制**：
    当**id**，**name**属性有值时，优先使用**id**，**name**和项目成员进行匹配，匹配失败再按**nick_name**匹配。
    **取值范围**：
    2~30个字符。
    **默认取值**：
    不涉及。
  --attribute.test_report
    optional    string    body    **参数解释**：
    测试报告。预设字段中，仅Bug有此字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50000个字符。
    **默认取值**：
    不涉及。
  --attribute.val_feature
    optional    string    body    **参数解释**：
    价值特性。SF/FE类型工作项对应的业务价值特性描述，用于关联业务价值和技术实现。
    **约束限制**：
    仅对SF/FE类型工作项生效，其他类型忽略此字段。
    **取值范围**：
    - yes：是
    - no：否
    **默认取值**：
    不涉及。
  --attribute.workload
    optional    string    body    **参数解释**：
    工作项计划工时。
    **约束限制**：
    保留一位小数。
    **取值范围**：
    0~999999999.9。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan BatchUpdateIpdIssues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchUpdateIpdIssues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attribute": {
      "analyse_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "assigned_cc": [
        {
          "id": "a360371833bf4c558f796fd707b44daf",
          "name": "这是用户名称",
          "nick_name": "测试昵称"
        }
      ],
      "assignee": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "baseline": "baselined",
      "business_domain": "software",
      "category": "RR",
      "checking_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "close_type": "问题转需求关闭",
      "custom_fields": [
        {
          "code": "c7073388365101674496",
          "value": 881467547473321987
        }
      ],
      "delivered_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "description": "这是工作项的描述",
      "develop_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "doing_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "expect_delivery_time": "1717920000000",
      "expected_repair_date": 1732093400000,
      "feature_set": 956584293264568320,
      "fixed_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "found_iteration": 1067820589673181181,
      "found_pi": 1067820589673181185,
      "function_scene": "用户在弱网环境下快速加载页面",
      "ir2feature": 956584293264568320,
      "ir2rr": 956559072707911681,
      "labels": [
        {
          "category_types": [
            {}
          ],
          "color": "#6DDEBB",
          "id": 956308025419804673,
          "label_type": "requirement",
          "title": "红色标签"
        }
      ],
      "link": "881467547473321986,881467547473321987",
      "need_break": "yes",
      "no_break_reason": "不需要分解",
      "parent_id": 956239067176935424,
      "plan_end_date": 1719136000000,
      "plan_iteration": 1067820589673181185,
      "plan_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "plan_pi": 956200745322848257,
      "plan_start_date": "1716710400000",
      "plan_test_end_date": "1717315200000",
      "priority": "中",
      "processing_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "promised": true,
      "reason_analysis": "代码未合入",
      "recipient": [
        {
          "id": "a360371833bf4c558f796fd707b44daf",
          "name": "这是用户名称",
          "nick_name": "测试昵称"
        }
      ],
      "related_network_security": "yes",
      "repair_solution": "合入代码即可修复",
      "researchanddevelop_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "security_level": 1107549762994176003,
      "severity": "严重",
      "status": "Start",
      "submitted_by": [
        {
          "id": "a360371833bf4c558f796fd707b44daf",
          "name": "这是用户名称",
          "nick_name": "测试昵称"
        }
      ],
      "sys_activation_reason": "问题复现",
      "sys_no_develop_reason": "需求暂缓，等待市场反馈",
      "sys_no_repair_reason": "非问题无需修复",
      "sys_return_reason": "问题未修复，需要退回重新修改",
      "test_failures_times": 1,
      "test_owner": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "这是用户名称",
        "nick_name": "测试昵称"
      },
      "test_report": "测试验证通过",
      "val_feature": "提升用户体验的核心功能",
      "workload": 20
    },
    "id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan BatchUpdateIpdIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].success.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].success.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].success.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].success.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  result.[N].failed.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].failed.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].failed.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].failed.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].undeleted_trees.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    **参数解释**：
    操作失败原因。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "failed": [],
      "success": [
        {
          "id": "957294446158852096",
          "operate_time": "1706607114000",
          "operator": "a360371833bf4c558f796fd707b44daf"
        },
        {
          "id": "957315051394478080",
          "operate_time": "1706607114000",
          "operator": "a360371833bf4c558f796fd707b44daf"
        }
      ]
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02175202",
  "error_msg": "工作项在变更评审中"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
