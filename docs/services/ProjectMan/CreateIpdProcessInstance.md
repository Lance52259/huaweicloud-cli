# CreateIpdProcessInstance

创建变更评审单，适用于基线评审（BR）和通用评审（GR）单

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/process-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    optional    string    query    提出项目的domainId
  --operate_type
    optional    string    query    操作类型
  --category
    required    string    body    类别
  --description
    required    string    body    描述
  --status
    required    string    body    状态
  --title
    required    string    body    标题
  --attachDocuments.[N]
    optional    array<string>    body    关联文件
  --attachWikis.[N]
    optional    array<string>    body    关联wiki
  --cc.[N]
    optional    array<string>    body    抄送人列表
  --ccbs.[N].user_id
    optional    string    body    用户ID
  --cos.[N].after_change
    optional    string    body    变更后
  --cos.[N].before_change
    optional    string    body    变更前
  --cos.[N].change_type
    optional    string    body    变更类型
  --cos.[N].issue_category
    optional    string    body    工作项类型
  --cos.[N].issue_id
    optional    string    body    工作项ID
  --cos.[N].number
    optional    string    body    工作项编号
  --local_attachment_names.[N]
    optional    array<string>    body    关联文件名
  --need_approval
    optional    boolean    body    是否需要决策人审批
  --opinions.[N].curr_owner
    optional    string    body    当前责任人
  --opinions.[N].user_id
    optional    string    body    用户ID
  --plan_end_date
    optional    string    body    计划完成日期时间戳，不可早于计划开始日期
  --plan_start_date
    optional    string    body    计划开始日期时间戳，不可晚于计划完成日期
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateIpdProcessInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateIpdProcessInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachDocuments": [
      {}
    ],
    "attachWikis": [
      {}
    ],
    "category": "BR",
    "cc": [
      {}
    ],
    "ccbs": [
      {
        "user_id": "09d25f5d3f80d2881fd7c008ecf1622b"
      }
    ],
    "cos": [
      {
        "after_change": "{\"view\":{},\"execute\":{}}",
        "before_change": "{\"view\":{}}",
        "change_type": "Modify",
        "issue_category": "IR",
        "issue_id": "1152322333787987968",
        "number": "IR20250716625228"
      }
    ],
    "description": "\u003cp\u003e\u003cstrong\u003e【基线评审背景】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【基线评审价值】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【基线评审详情】\u003c/strong\u003e\u003c/p\u003e\u003cbr\u003e",
    "local_attachment_names": [
      {}
    ],
    "need_approval": true,
    "opinions": [
      {
        "curr_owner": "09d25f5d3f80d2881fd7c008ecf1622b",
        "user_id": "09d25f5d3f80d2881fd7c008ecf1622b"
      }
    ],
    "plan_end_date": "1724947200000",
    "plan_start_date": "1724342400000",
    "status": "ToBeReviewed，Committed",
    "title": "BR"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain_id": "value",
    "operate_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateIpdProcessInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    success：响应成功。
    error：响应失败
  message
    string    返回消息
  result.cc
    string    抄送人列表
  result.approver
    string    决策人ID
  result.description
    string    评审单描述，列表接口不返回描述信息
  result.closed_time
    string    评审单完成时间
  result.reviewer
    string    评审专家ID，逗号分隔
  result.type
    string    类型
  result.title
    string    评审单标题
  result.modified_date
    string    评审单最后修改时间戳
  result.created_by.watcher
    string    观察者
  result.created_by.user_id
    string    用户ID
  result.created_by.user_num_id
    string    用户数字id
  result.created_by.user_name
    string    用户名
  result.created_by.domain_id
    string    租户id
  result.created_by.domain_name
    string    租户名称
  result.created_by.nick_name
    string    用户昵称
  result.created_by.role_id
    string    角色id
  result.created_by.role_name
    string    角色名
  result.created_by.image_id
    string    用户头像
  result.created_by.region
    string    区域
  result.created_by.opinion
    string    意见
  result.created_by.description
    string    描述
  result.created_by.owner
    string    责任人
  result.created_by.ccbId
    string    评审id
  result.created_by.has_removed
    string    是否已移出项目
  result.domain_id
    string    租户id
  result.number
    string    评审单编号
  result.need_approval
    boolean    是否需要审批
  result.br2co
    string    基线评审对象
  result.modified_by.watcher
    string    观察者
  result.modified_by.user_id
    string    用户ID
  result.modified_by.user_num_id
    string    用户数字id
  result.modified_by.user_name
    string    用户名
  result.modified_by.domain_id
    string    租户id
  result.modified_by.domain_name
    string    租户名称
  result.modified_by.nick_name
    string    用户昵称
  result.modified_by.role_id
    string    角色id
  result.modified_by.role_name
    string    角色名
  result.modified_by.image_id
    string    用户头像
  result.modified_by.region
    string    区域
  result.modified_by.opinion
    string    意见
  result.modified_by.description
    string    描述
  result.modified_by.owner
    string    责任人
  result.modified_by.ccbId
    string    评审id
  result.modified_by.has_removed
    string    是否已移出项目
  result.approval_time
    string    评审时间
  result.plan_end_date
    string    计划完成时间
  result.id
    string    评审单ID
  result.state
    string    评审单工作状态，取值为"正在工作","作废"
  result.created_date
    string    创建时间
  result.category
    string    类别
  result.plan_start_date
    string    计划开始时间
  result.review_config.approval_type
    integer    审批类型
  result.review_config.ratio_value
    string    审批进度
  result.review_config.skip_decisioning
    boolean    是否跳过决策
  result.review_config.approval_roles
    string    决策角色
  result.review_config.review_roles
    string    审批角色
  result.status.code
    string    状态码
  result.status.name
    string    状态
  result.stage
    string    阶段
  result.opinions.[N].id
    string    id
  result.opinions.[N].type
    string    类型
  result.opinions.[N].state
    string    状态
  result.opinions.[N].status
    string    状态
  result.opinions.[N].region
    string    区域
  result.opinions.[N].category
    string    类型
  result.opinions.[N].title
    string    标题
  result.opinions.[N].rounds
    string    范围
  result.opinions.[N].opinion
    string    观察者
  result.opinions.[N].description
    string    描述
  result.opinions.[N].modified_by
    string    修改人
  result.opinions.[N].modified_date
    string    修改时间
  result.opinions.[N].created_by.watcher
    string    观察者
  result.opinions.[N].created_by.user_id
    string    用户ID
  result.opinions.[N].created_by.user_num_id
    string    用户数字id
  result.opinions.[N].created_by.user_name
    string    用户名
  result.opinions.[N].created_by.domain_id
    string    租户id
  result.opinions.[N].created_by.domain_name
    string    租户名称
  result.opinions.[N].created_by.nick_name
    string    昵称
  result.opinions.[N].created_by.role_id
    string    角色id
  result.opinions.[N].created_by.role_name
    string    角色名
  result.opinions.[N].created_by.image_id
    string    用户头像
  result.opinions.[N].created_by.region
    string    区域
  result.opinions.[N].created_by.opinion
    string    意见
  result.opinions.[N].created_by.description
    string    描述
  result.opinions.[N].created_by.owner
    string    责任人
  result.opinions.[N].created_by.ccbId
    string    评审id
  result.opinions.[N].created_by.has_removed
    string    是否已移出项目
  result.opinions.[N].created_date
    string    创建时间
  result.opinions.[N].tenant_id
    string    租户id
  result.opinions.[N].domain_id
    string    项目ID
  result.opinions.[N].issue_category
    string    工作项类型
  result.opinions.[N].issue_id
    string    工作项ID
  result.opinions.[N].curr_owner.watcher
    string    观察者
  result.opinions.[N].curr_owner.user_id
    string    用户ID
  result.opinions.[N].curr_owner.user_num_id
    string    用户数字id
  result.opinions.[N].curr_owner.user_name
    string    用户名
  result.opinions.[N].curr_owner.domain_id
    string    租户id
  result.opinions.[N].curr_owner.domain_name
    string    租户名
  result.opinions.[N].curr_owner.nick_name
    string    昵称
  result.opinions.[N].curr_owner.role_id
    string    角色id
  result.opinions.[N].curr_owner.role_name
    string    角色名
  result.opinions.[N].curr_owner.image_id
    string    用户头像
  result.opinions.[N].curr_owner.region
    string    区域
  result.opinions.[N].curr_owner.opinion
    string    意见
  result.opinions.[N].curr_owner.description
    string    描述
  result.opinions.[N].curr_owner.owner
    string    责任人
  result.opinions.[N].curr_owner.ccbId
    string    评审id
  result.opinions.[N].curr_owner.has_removed
    string    是否已移出项目
  result.opinions.[N].co_id
    string    变更对象id
  result.opinions.[N].user_id
    string    用户ID
  result.opinions.[N].opinion_issue_id
    string    评审工作项ID
  result.opinions.[N].opinion_issue_category
    string    评审工作项类型
  result.opinion_comments.[N]
    array<string>    评审意见
  result.attachments.[N]
    array<string>    附件
  result.wikis.[N]
    array<string>    关联wiki
  result.associatedocuments.[N]
    array<string>    关联文档
  result.cos.[N].region
    string    区域
  result.cos.[N].category
    string    变更对象工作项类型，此处固定为CO
  result.cos.[N].title
    string    评审单标题
  result.cos.[N].status
    string    变更对象状态
  result.cos.[N].assignee.watcher
    string    观察者
  result.cos.[N].assignee.user_id
    string    用户ID
  result.cos.[N].assignee.user_num_id
    string    用户数字id
  result.cos.[N].assignee.user_name
    string    用户名
  result.cos.[N].assignee.domain_id
    string    租户id
  result.cos.[N].assignee.domain_name
    string    租户名
  result.cos.[N].assignee.nick_name
    string    用户昵称
  result.cos.[N].assignee.role_id
    string    角色id
  result.cos.[N].assignee.role_name
    string    角色名
  result.cos.[N].assignee.image_id
    string    用户头像
  result.cos.[N].assignee.region
    string    区域
  result.cos.[N].assignee.opinion
    string    评审信息
  result.cos.[N].assignee.description
    string    描述
  result.cos.[N].assignee.owner
    string    当前处理人
  result.cos.[N].assignee.ccbId
    string    评审对象id
  result.cos.[N].assignee.has_removed
    string    用户是否已移出项目
  result.cos.[N].description
    string    评审单描述
  result.cos.[N].number
    string    变更对象关联的工作项编号
  result.cos.[N].order
    string    排序
  result.cos.[N].co2cr
    string    关联的变更评审标识
  result.cos.[N].co2br
    string    关联的基线评审标识
  result.cos.[N].co2gr
    string    关联的通用评审标识
  result.cos.[N].id
    string    审批对象Id
  result.cos.[N].type
    string    评审单类型
  result.cos.[N].state
    string    评审单工作状态，取值为"正在工作","作废"
  result.cos.[N].before_change
    string    变更对象工作项修改前内容
  result.cos.[N].after_change
    string    变更对象修改后内容
  result.cos.[N].modified_by
    string    评审单最后修改人
  result.cos.[N].modified_date
    string    评审单最后修改时间
  result.cos.[N].created_by
    string    评审单创建人
  result.cos.[N].created_date
    string    评审单创建时间
  result.cos.[N].tenant_id
    string    工作项所属租户ID，可通过[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**tenant_id**字段的值就是工作项所属租户id
  result.cos.[N].status_map
    string    工作项状态
  result.cos.[N].domain_id
    string    租户id
  result.cos.[N].source_system
    string    源系统
  result.cos.[N].source_system_link
    string    源系统链接
  result.cos.[N].issue_category
    string    变更对象关联的工作项类型
  result.cos.[N].issue_id
    string    工作项ID
  result.cos.[N].issue_status.id
    string    状态id
  result.cos.[N].issue_status.belonging
    string    **参数解释**：
    工作项的状态属性。
    **取值范围**：
    START、IN_PROGRESS、END。
  result.cos.[N].issue_status.space_id
    string    空间id
  result.cos.[N].issue_status.name
    string    状态名称
  result.cos.[N].issue_status.code
    string    状态码
  result.cos.[N].issue_status.definition_type
    string    定义类型
  result.cos.[N].issue_status.belong_definition_type
    integer    所属字段定义类型
  result.cos.[N].issue_status.display_value
    string    显示值
  result.cos.[N].issue_status.position
    integer    排序位置
  result.cos.[N].issue_status.displayable
    integer    可显示
  result.cos.[N].issue_status.editable
    integer    可编辑
  result.cos.[N].issue_status.deletable
    integer    可删除
  result.cos.[N].issue_status.mutable
    integer    可变的
  result.cos.[N].issue_status.title_py
    string    状态拼音
  result.cos.[N].issue_status.created_by
    string    状态创建人
  result.cos.[N].issue_status.created_date
    string    状态创建时间
  result.cos.[N].issue_status.modified_date
    string    状态最后修改时间
  result.cos.[N].issue_status.modified_by
    string    状态最后修改人
  result.cos.[N].issue_status.linkage_node_fields
    boolean    是否链接节点字段
  result.cos.[N].issue_severity
    string    工作项严重程度
  result.cos.[N].issue_priority.id
    string    id
  result.cos.[N].issue_priority.display_value
    string    显示名称
  result.cos.[N].issue_priority.value
    string    值
  result.cos.[N].issue_priority.code
    string    编码
  result.cos.[N].issue_priority.value_py
    string    值(拼音首字母)
  result.cos.[N].issue_priority.sequence
    integer    序列
  result.cos.[N].issue_priority.level
    integer    层级
  result.cos.[N].issue_priority.domain_id
    string    项目ID
  result.cos.[N].issue_priority.belong_definition_type
    string    所属定义级别
  result.cos.[N].domain_title
    string    归属项目名称
  result.cos.[N].src_domain_title
    string    提出项目名称
  result.cos.[N].issue_assignee_name
    string    责任人昵称
  result.cos.[N].change_reason
    string    评审原因
  result.cos.[N].change_type
    string    评审类型
  result.cos.[N].source_system_id
    string    源系统id
  result.cos.[N].change_description
    string    评审描述
  result.cos.[N].has_deleted
    string    是否已删除
  result.cos.[N].approval_phase_result
    string    评审结果
  result.cos.[N].approval_complete_time
    string    评审完成时间
  result.cos.[N].ccb_description
    string    评审描述
  result.cos.[N].actual_ccb
    string    评审专家
  result.cos.[N].ccbs
    string    审批信息列表
  result.cos.[N].ccb_info
    string    评审信息
  result.cos.[N].opinions
    string    变更对象评审专家Id列表（创建变更评审时使用）
  result.cos.[N].opinion_comments
    string    评审意见
  result.cos.[N].approval_time
    string    审批时间
  result.cos.[N].src_domain_id
    string    租户id
  result.cos.[N].cross_domain
    string    是否跨租户
  result.cos.[N].domain_moved
    string    归属项目是否迁移
  result.cos.[N].reviewer.[N]
    array<string>    评审专家
  result.cos.[N].approver.[N]
    array<string>    决策人
  result.cos.[N].rounds
    string    评审轮次
  result.cos.[N].last_round_result
    string    最近一轮决策结果
  result.approval_phase_result
    string    评审结果
  result.ccbs.[N].watcher
    string    观察者
  result.ccbs.[N].user_id
    string    用户ID
  result.ccbs.[N].user_num_id
    string    用户数字id
  result.ccbs.[N].user_name
    string    用户名
  result.ccbs.[N].domain_id
    string    租户id
  result.ccbs.[N].domain_name
    string    租户名
  result.ccbs.[N].nick_name
    string    用户昵称
  result.ccbs.[N].role_id
    string    角色id
  result.ccbs.[N].role_name
    string    角色名
  result.ccbs.[N].image_id
    string    用户头像id
  result.ccbs.[N].region
    string    区域
  result.ccbs.[N].opinion
    string    评审信息
  result.ccbs.[N].description
    string    描述信息
  result.ccbs.[N].owner
    string    当前处理人
  result.ccbs.[N].ccbId
    string    评审对象id
  result.ccbs.[N].has_removed
    string    用户已移出项目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "category": "CR",
    "cc": [
      {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "devcloud_devcloud_01",
        "nick_name": "测试账号"
      }
    ],
    "cos": [
      {
        "after_change": "{\"view\":{\"description\":\"\u003cp\u003e【故障现象描述】\u003c/p\u003e\u003cp\u003ex\u003c/p\u003e\u003cp\u003e【环境信息】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【故障现场定位开发人员】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【开发定位初步原因】\u003c/p\u003e\"},\"execute\":{\"description\":\"\u003cp\u003e【故障现象描述】\u003c/p\u003e\u003cp\u003ex\u003c/p\u003e\u003cp\u003e【环境信息】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【故障现场定位开发人员】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【开发定位初步原因】\u003c/p\u003e\"},\"snapshot\":{\"found_iteration\":null,\"type\":\"bug\",\"test_failures_times\":\"0\",\"number\":\"BUG20241209780441\",\"convolution_actual_hours\":null,\"path\":\"/1072968362439385089\",\"workload_man_day\":null,\"id\":\"1072968362439385089\",\"state\":\"正在工作\",\"sys_no_repair_reason\":null,\"module\":null,\"priority\":null,\"found_env\":null,\"sys_activation_reason\":null,\"assignee\":{\"watcher\":0,\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_num_id\":4091,\"user_name\":\"devcloud_devcloud_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"domain_name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\",\"role_id\":\"257bbf34272649dd909bb35dfe27d126,05d9444b66cc4d5090ef3180a3096c91\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\",\"image_id\":\"\",\"region\":\"\",\"has_removed\":\"\"},\"close_type\":null,\"status\":{\"id\":\"1072203303913304105\",\"belonging\":\"START\",\"space_id\":\"1072203303493873664\",\"name\":\"分析\",\"status_category\":\"\",\"code\":\"Analyse\",\"definition_type\":\"5\",\"belong_definition_type\":3,\"belong_scope\":\"\",\"display_value\":\"分析\",\"position\":2,\"displayable\":1,\"editable\":1,\"deletable\":1,\"mutable\":1,\"title_py\":\"fx\",\"builtin\":false,\"label\":\"\",\"description\":\"\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"created_userinfo\":null,\"created_on\":\"\",\"created_date\":1733591588000,\"modified_date\":1733591588000,\"modified_by\":\"a360371833bf4c558f796fd707b44daf\",\"category_code\":[],\"editing_fields\":[],\"associate\":null,\"linkage_node_fields\":false},\"tenant_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"plan_pi\":null,\"repair_solution\":null,\"plan_end_date\":null,\"expected_repair_date\":null,\"plan_iteration\":null,\"cascade_delete\":\"none\",\"issue_opinion_id\":null,\"modified_by\":{\"watcher\":0,\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_num_id\":4091,\"user_name\":\"devcloud_devcloud_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"domain_name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\",\"role_id\":\"257bbf34272649dd909bb35dfe27d126,05d9444b66cc4d5090ef3180a3096c91\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\",\"image_id\":\"\",\"region\":\"\",\"has_removed\":\"\"},\"position_float\":\"10000000000.0000000000\",\"belong_inside\":\"1\",\"regression_failure_number\":\"0\",\"src_domain\":{\"id\":\"1072203303493873664\",\"name\":\"beta-m2-wyl-021\",\"title\":\"beta-m2-wyl-021\",\"project_id\":\"b248a70bc6434e6bad54c8e73a222dca\",\"parent_id\":\"\",\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10002\",\"children\":[]},\"domain_id\":{\"id\":\"1072203303493873664\",\"name\":\"beta-m2-wyl-021\",\"title\":\"beta-m2-wyl-021\",\"project_id\":\"b248a70bc6434e6bad54c8e73a222dca\",\"parent_id\":\"\",\"category\":\"Project\",\"created_by\":\"a360371833bf4c558f796fd707b44daf\",\"model_id\":\"10002\",\"children\":[]},\"send_from\":\"\",\"send_to\":\"\",\"stay_days\":2,\"test_report\":null,\"assigned_cc\":null,\"return_reason\":null,\"submit_time\":1733745191791,\"workitem2label\":null,\"close_time\":null,\"modified_date\":1733887226000,\"created_by\":{\"watcher\":0,\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_num_id\":4091,\"user_name\":\"devcloud_devcloud_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"domain_name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\",\"role_id\":\"257bbf34272649dd909bb35dfe27d126,05d9444b66cc4d5090ef3180a3096c91\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\",\"image_id\":\"\",\"region\":\"\",\"has_removed\":\"\"},\"activate_times\":\"0\",\"status_modified_date\":1733745192515,\"parent_id\":null,\"business_domain\":null,\"found_pi\":null,\"region\":\"example\",\"reason_analysis\":null,\"link\":\"\",\"is_suspended\":null,\"origin_id\":\"1072968362439385089\",\"change_status\":{\"id\":\"1072203303896526856\",\"display_value\":\"未变更\",\"value\":\"unchange\",\"code\":\"unchange\",\"value_py\":\"unchange\",\"sequence\":1.0,\"level\":1,\"domain_id\":\"1072203303493873664\",\"belong_definition_type\":\"5\"},\"title\":\"21-Bug-01\",\"sum_workload_man_day\":null,\"plan_start_date\":null,\"severity\":{\"id\":\"1072203303896526851\",\"display_value\":\"提示\",\"value\":\"提示\",\"code\":\"提示\",\"value_py\":\"ts\",\"sequence\":1.0,\"level\":1,\"domain_id\":\"1072203303493873664\",\"belong_definition_type\":\"5\"},\"convolution_plan_hours\":null,\"submitted_by\":[{\"watcher\":0,\"user_id\":\"a360371833bf4c558f796fd707b44daf\",\"user_num_id\":4091,\"user_name\":\"devcloud_devcloud_01\",\"domain_id\":\"4e919d73499648e3b0292cd3cbef806a\",\"domain_name\":\"devcloud_devcloud_01\",\"nick_name\":\"测试账号\",\"role_id\":\"257bbf34272649dd909bb35dfe27d126,05d9444b66cc4d5090ef3180a3096c91\",\"role_name\":\"项目经理,项目管理员\",\"role_alias_name\":\"Project manager,Project admin\",\"role_code\":\"Project manager,project_admin\",\"image_id\":\"\",\"region\":\"\",\"has_removed\":\"\"}],\"sys_return_reason\":null,\"issue_review_id\":null,\"created_date\":1733745192388,\"category\":\"Bug\",\"setup\":true,\"collaborative_status\":[],\"parent_status\":\"no\"}}",
        "approver": [
          "a360371833bf4c558f796fd707b44daf"
        ],
        "before_change": "{\"view\":{\"description\":\"\u003cp\u003e【故障现象描述】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【环境信息】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【故障现场定位开发人员】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【开发定位初步原因】\u003c/p\u003e\"}}",
        "category": "CO",
        "ccbs": [
          {
            "id": "a360371833bf4c558f796fd707b44daf",
            "name": "devcloud_devcloud_01",
            "nick_name": "测试账号"
          }
        ],
        "change_type": "Modify",
        "co2review": "1073568012549795840",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1733888157000",
        "description": "\u003cp\u003e【故障现象描述】\u003c/p\u003e\u003cp\u003ex\u003c/p\u003e\u003cp\u003e【环境信息】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【故障现场定位开发人员】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【开发定位初步原因】\u003c/p\u003e",
        "id": "1073568002185670656",
        "issue_category": "Bug",
        "issue_id": "1072968362439385089",
        "issue_number": "BUG20241209780441",
        "modified_by": "a360371833bf4c558f796fd707b44daf",
        "modified_date": "1733888157000",
        "opinions": [
          {}
        ],
        "reviewer": [
          "a360371833bf4c558f796fd707b44daf"
        ],
        "status": "ToBeReviewed"
      }
    ],
    "created_by": {
      "id": "a360371833bf4c558f796fd707b44daf",
      "name": "devcloud_devcloud_01",
      "nick_name": "测试账号"
    },
    "created_time": "1733888160000",
    "description": "\u003cp\u003e\u003cstrong\u003e【变更评审背景】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e1\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【变更评审价值】\u003c/strong\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cstrong\u003e【变更评审详情】\u003c/strong\u003e\u003c/p\u003e",
    "id": "1073568012549795840",
    "modified_by": {
      "id": "a360371833bf4c558f796fd707b44daf",
      "name": "devcloud_devcloud_01",
      "nick_name": "测试账号"
    },
    "modified_time": "1733888160000",
    "need_approval": "true",
    "number": "CR20241211782294",
    "plan_end_date": "1735574400000",
    "plan_start_date": "1733673600000",
    "state": "正在工作",
    "status": {
      "code": "ToBeReviewed",
      "display_value": "待评审"
    },
    "title": "21-CR-10x"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
