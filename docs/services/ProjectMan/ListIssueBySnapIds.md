# ListIssueBySnapIds

根据快照ID查询该快照的工作项信息。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/baseline-snapshots/query-with-ids`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ids.[N]
    required    array<string>    body    快照的ID数组。可以通过查询工作项快照列表接口获取，响应消息体中的id字段的值就是工作项快照ID。
  --simple_result
    optional    boolean    body    是否返回工作项简要信息。 当值为false时ids中仅支持5个快照ID；值为true时，ids最多支持50个快照ID。
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIssueBySnapIds --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIssueBySnapIds --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "simple_result": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan ListIssueBySnapIds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    请求返回的结果信息。
  code
    string    请求状态码。
  issues.[N].sys_analysis_conclusion
    string    **参数解释：** 
    分析结论，通常在接纳RR时填写。
    **取值范围：** 
    不涉及。
  issues.[N].sys_remark
    string    **参数解释：** 
    备注。通常在提交验收RR时填写。
    **取值范围：** 
    不涉及。
  issues.[N].promised.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].promised.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].promised.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].promised.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].promised.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].promised.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].promised.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].promised.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].promised.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].type
    string    **参数解释：** 
    工作项的分类。
    **取值范围：** 
    - requirement
    - raw requirement
    - bug
    - task
    - feature
  issues.[N].belong_inside
    string    **参数解释：** 
    标识工作项是否跨项目提交。
    **取值范围：** 
    - 1：跨项目提交工作项。
    - 0：非跨项目提交工作项。
  issues.[N].src_domain.id
    string    **参数解释：** 
    项目空间的唯一Id。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.name
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.title
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.project_id
    string    **参数解释：** 
    项目空间对应的32位UUId。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.parent_id
    string    **参数解释：** 
    项目空间的父项目空间Id，仅在项目群中使用。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.category
    string    **参数解释：** 
    项目空间类型。
    **取值范围：** 
    -  Project：项目
    - Group：项目群
  issues.[N].src_domain.created_by
    string    **参数解释：** 
    项目空间创建人Id。
    **取值范围：** 
    不涉及。
  issues.[N].src_domain.model_id
    string    **参数解释：** 
    项目空间对应的模型Id。
    **取值范围：** 
    不涉及。
    - 10001：系统设备类
    - 10002：独立软件类
    - 10003：自营软件/云服务类
  issues.[N].domain_id.id
    string    **参数解释：** 
    项目空间的唯一Id。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.name
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.title
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.project_id
    string    **参数解释：** 
    项目空间对应的32位UUId。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.parent_id
    string    **参数解释：** 
    项目空间的父项目空间Id，仅在项目群中使用。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.category
    string    **参数解释：** 
    项目空间类型。
    **取值范围：** 
    -  Project：项目
    - Group：项目群
  issues.[N].domain_id.created_by
    string    **参数解释：** 
    项目空间创建人Id。
    **取值范围：** 
    不涉及。
  issues.[N].domain_id.model_id
    string    **参数解释：** 
    项目空间对应的模型Id。
    **取值范围：** 
    不涉及。
    - 10001：系统设备类
    - 10002：独立软件类
    - 10003：自营软件/云服务类
  issues.[N].send_from
    string    **参数解释：** 
    原始需求的协同上游需求Id。
    **取值范围：** 
    不涉及。
  issues.[N].number
    string    **参数解释：** 
    工作项编号，由工作项类型+年月日+6位随机数组成。
    **取值范围：** 
    不涉及。
  issues.[N].send_to
    string    **参数解释：** 
    原始需求的协同下游需求Id。
    **取值范围：** 
    不涉及。
  issues.[N].path
    string    **参数解释：** 
    工作项父子挂载路径关系。
    **取值范围：** 
    不涉及。
  issues.[N].workload_man_day
    string    **参数解释：** 
    工作项计划工时。
    **取值范围：** 
    不涉及。
  issues.[N].sys_check_conclusion
    string    **参数解释：** 
    验收结论。通常是验收RR时填写。
    **取值范围：** 
    不涉及。
  issues.[N].id
    string    **参数解释：** 
    工作项唯一Id。
    **取值范围：** 
    不涉及。
  issues.[N].state
    string    **参数解释：** 
    工作项生命周期。
    **取值范围：** 
    - 正在工作：可正常操作的工作项；
    - 作废：软删除后的工作项，可在回收站恢复；
    - 删除：彻底删除后的工作项，无法恢复。
  issues.[N].stay_days
    integer    **参数解释：** 
    工作项在当前状态的停留天数。
    **取值范围：** 
    不涉及。
  issues.[N].assigned_cc.[N].user_id
    string    用户ID。
  issues.[N].assigned_cc.[N].user_num_id
    integer    用户短ID。
  issues.[N].assigned_cc.[N].user_name
    string    用户名称。
  issues.[N].assigned_cc.[N].domain_id
    string    用户所属域ID。
  issues.[N].assigned_cc.[N].domain_name
    string    租户名称。
  issues.[N].assigned_cc.[N].nick_name
    string    用户昵称。
  issues.[N].assigned_cc.[N].role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].assigned_cc.[N].role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].assigned_cc.[N].role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].submit_time
    string    **参数解释：** 
    工作项提交时间，指工作项进入工作流的时间，而不是创建时间。
    **取值范围：** 
    不涉及。
  issues.[N].workitem2label.[N].id
    string    **参数解释：** 
    标签Id。
    **约束限制：** 
    最小长度：18，最大长度：19。
    **取值范围：** 
    不涉及。
  issues.[N].workitem2label.[N].category
    string    **参数解释：** 
    对象类型。
    **约束限制：** 
    固定为Label，表示当前对象类型为标签。
    **取值范围：** 
    不涉及。
  issues.[N].workitem2label.[N].label_type
    string    **参数解释：** 
    标签所属的工作项的类别。
    **取值范围：** 
    - requirement
    - raw requirement
    - bug
    - task
    - feature
  issues.[N].workitem2label.[N].color
    string    **参数解释：** 
    标签颜色的RGB值。
    **取值范围：** 
    - #86CAFF
    - #6DDEBB
    - #A6DD82
    - #FAC20A 
    - #FA9841
    - #F66F6A
    - #F3689A
    - #A97AF8
    - #71757F
    - #5E7CE0
    - #207AB3
    - #169E6C
    - #6CA83B
    - #B58200
    - #B54E04
    - #B02121
    - #AD215B
    - #572DB3
    - #4F4F4F
    - #3C51A6
  issues.[N].workitem2label.[N].title
    string    **参数解释：** 
    标签标题。
    **约束限制：** 
    最小长度：1，最大长度：30。
  issues.[N].workitem2label.[N].type
    string    **参数解释：** 
    表示当前对象数据类型为标签。
    **约束限制：** 
    固定为label。
    **取值范围：** 
    label。
  issues.[N].workitem2label.[N].state
    string    **参数解释：** 
    标签的生命周期。
    **取值范围：** 
    - 正在工作
    - 作废
    - 删除
  issues.[N].workitem2label.[N].modified_by
    string    **参数解释：** 
    最近修改人。
    **约束限制：** 
    不涉及。
  issues.[N].sys_return_conclusion
    string    **参数解释：** 
    退回原因。通常为退回RR/Bug时填写。
    **取值范围：** 
    不涉及。
  issues.[N].close_time
    string    **参数解释：** 
    工作项完成时间。
    **取值范围：** 
    不涉及。
  issues.[N].priority.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].priority.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].priority.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].priority.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].priority.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].priority.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].priority.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].priority.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].priority.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].modified_date
    string    **参数解释：** 
    工作项最新修改时间。
    **取值范围：** 
    不涉及。
  issues.[N].created_by.user_id
    string    用户ID。
  issues.[N].created_by.user_num_id
    integer    用户短ID。
  issues.[N].created_by.user_name
    string    用户名称。
  issues.[N].created_by.domain_id
    string    用户所属域ID。
  issues.[N].created_by.domain_name
    string    租户名称。
  issues.[N].created_by.nick_name
    string    用户昵称。
  issues.[N].created_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].created_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].created_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].break_status.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].break_status.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].status_modified_date
    string    **参数解释：** 
    工作项上一次流转状态的时间，可用于计算停留天数。unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].expect_delivery_time
    string    **参数解释：** 
    期望完成时间。Unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].parent_id
    string    **参数解释：** 
    工作项的父工作项Id。
    **取值范围：** 
    不涉及。
  issues.[N].assignee.user_id
    string    用户ID。
  issues.[N].assignee.user_num_id
    integer    用户短ID。
  issues.[N].assignee.user_name
    string    用户名称。
  issues.[N].assignee.domain_id
    string    用户所属域ID。
  issues.[N].assignee.domain_name
    string    租户名称。
  issues.[N].assignee.nick_name
    string    用户昵称。
  issues.[N].assignee.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].assignee.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].assignee.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].region
    string    **参数解释：** 
    工作项所属租户的域。
    **取值范围：** 
    不涉及。
  issues.[N].status.id
    string    状态ID。
  issues.[N].status.belonging
    string    工作项的状态属性。
  issues.[N].status.space_id
    string    状态所属的项目空间ID。
  issues.[N].status.name
    string    状态名称。
  issues.[N].status.code
    string    状态code值。
  issues.[N].status.definition_type
    string    状态定义级别，1,2,3为系统级，4为租户自定义，5为项目自定义。
  issues.[N].status.belong_definition_type
    integer    状态归属定义级别，1,2,3为系统级，4为租户自定义，5为项目自定义。区别于definition_type。如果为系统级和租户自定义级，在项目中会复制一份元数据，归属于项目空间。
  issues.[N].status.display_value
    string    状态名称，和name值相同。
  issues.[N].status.position
    integer    位置顺序。
  issues.[N].status.displayable
    integer    是否显示。
  issues.[N].status.editable
    integer    是否可编辑。
  issues.[N].status.deletable
    integer    是否可删除。
  issues.[N].status.mutable
    integer    是否可变，即是否为固定值。
  issues.[N].status.title_py
    string    标题的拼音首字母。
  issues.[N].status.created_by
    string    创建人用户ID。
  issues.[N].status.created_date
    integer    创建时间。Unix时间戳，精度为毫秒。
  issues.[N].status.modified_date
    integer    最近修改时间。Unix时间戳，精度为毫秒。
  issues.[N].status.modified_by
    string    最近修改人用户ID。
  issues.[N].status.linkage_node_fields
    boolean    工作流配置中用于标识是否新增“节点责任人/节点结束时间”。
  issues.[N].tenant_id
    string    **参数解释：** 
    工作项所属租户Id。
    **取值范围：** 
    不涉及。
  issues.[N].plan_pi.id
    string    **参数解释：**
    id（发布、迭代、里程碑的id）
    **取值范围：**
    不涉及
  issues.[N].plan_pi.title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  issues.[N].plan_pi.category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  issues.[N].plan_pi.description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  issues.[N].plan_pi.state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布
    - 作废：软删除后的发布，可在回收站恢复
    - 删除：彻底删除后的发布，无法恢复
  issues.[N].plan_pi.status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  issues.[N].plan_pi.created_by
    string    **参数解释：**
    创建人Id
    **取值范围：**
    不涉及
  issues.[N].plan_pi.modified_by
    string    **参数解释：**
    最近更新人Id
    **取值范围：**
    不涉及
  issues.[N].plan_pi.plan_start_date
    string    **参数解释：**
    计划开始时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].plan_pi.plan_end_date
    string    **参数解释：**
    计划完成时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].plan_pi.created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  issues.[N].plan_pi.parent_id
    string    **参数解释：**
    父工作项id
    **取值范围：**
    不涉及
  issues.[N].plan_pi.baseline
    string    **参数解释：**
    基线状态，枚举类型
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - baseline-reviewing：基线评审中
  issues.[N].plan_pi.workload
    string    **参数解释：**
    预估工作量
    **取值范围：**
    不涉及
  issues.[N].plan_pi.owner
    string    **参数解释：**
    责任人ID
    **取值范围：**
    不涉及
  issues.[N].link
    string    **参数解释：** 
    关联工作项的关系字段。多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].description
    string    **参数解释：** 
    工作项描述，最多支持50w字符。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].is_suspended.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].change_status.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].title
    string    **参数解释：** 
    工作项标题。
    **取值范围：** 
    不涉及。
  issues.[N].sum_workload_man_day
    string    **参数解释：** 
    工作项实际工时。
    **取值范围：** 
    不涉及。
  issues.[N].sys_close_reason
    string    **参数解释：** 
    工作项关闭原因。
    **取值范围：** 
    不涉及。
  issues.[N].sys_resubmit_reason
    string    **参数解释：** 
    重新提交原因，通常用于RR/Bug退回后重新提交。
    **取值范围：** 
    不涉及。
  issues.[N].plan_end_date
    string    **参数解释：** 
    工作项计划完成时间。
    **取值范围：** 
    不涉及。
  issues.[N].rr2ir
    string    **参数解释：** 
    RR的子IR的id。多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].category_layer_id
    string    **参数解释：** 
    工作项类型层级id。
    **取值范围：** 
    不涉及。
  issues.[N].submitted_by.[N].user_id
    string    用户ID。
  issues.[N].submitted_by.[N].user_num_id
    integer    用户短ID。
  issues.[N].submitted_by.[N].user_name
    string    用户名称。
  issues.[N].submitted_by.[N].domain_id
    string    用户所属域ID。
  issues.[N].submitted_by.[N].domain_name
    string    租户名称。
  issues.[N].submitted_by.[N].nick_name
    string    用户昵称。
  issues.[N].submitted_by.[N].role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].submitted_by.[N].role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].submitted_by.[N].role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].rr2us
    string    **参数解释：** 
    RR的子US的id，多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].sys_no_develop_reason
    string    **参数解释：** 
    工作项无需开发原因。
    **取值范围：** 
    不涉及。
  issues.[N].plan_iteration.id
    string    **参数解释：**
    id（发布、迭代、里程碑的id）
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  issues.[N].plan_iteration.description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布
    - 作废：软删除后的发布，可在回收站恢复
    - 删除：彻底删除后的发布，无法恢复
  issues.[N].plan_iteration.status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  issues.[N].plan_iteration.created_by
    string    **参数解释：**
    创建人Id
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.modified_by
    string    **参数解释：**
    最近更新人Id
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.plan_start_date
    string    **参数解释：**
    计划开始时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.plan_end_date
    string    **参数解释：**
    计划完成时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.parent_id
    string    **参数解释：**
    父工作项id
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.baseline
    string    **参数解释：**
    基线状态，枚举类型
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - baseline-reviewing：基线评审中
  issues.[N].plan_iteration.workload
    string    **参数解释：**
    预估工作量
    **取值范围：**
    不涉及
  issues.[N].plan_iteration.owner
    string    **参数解释：**
    责任人ID
    **取值范围：**
    不涉及
  issues.[N].sys_return_reason
    string    **参数解释：** 
    退回原因。通常用于RR/bug退回。
    **取值范围：** 
    不涉及。
  issues.[N].cascade_delete
    string    **参数解释：** 
    是否级联删除标记。
    **取值范围：** 
    不涉及。
  issues.[N].recipient.[N].user_id
    string    用户ID。
  issues.[N].recipient.[N].user_num_id
    integer    用户短ID。
  issues.[N].recipient.[N].user_name
    string    用户名称。
  issues.[N].recipient.[N].domain_id
    string    用户所属域ID。
  issues.[N].recipient.[N].domain_name
    string    租户名称。
  issues.[N].recipient.[N].nick_name
    string    用户昵称。
  issues.[N].recipient.[N].role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].recipient.[N].role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].recipient.[N].role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].modified_by.user_id
    string    用户ID。
  issues.[N].modified_by.user_num_id
    integer    用户短ID。
  issues.[N].modified_by.user_name
    string    用户名称。
  issues.[N].modified_by.domain_id
    string    用户所属域ID。
  issues.[N].modified_by.domain_name
    string    租户名称。
  issues.[N].modified_by.nick_name
    string    用户昵称。
  issues.[N].modified_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  issues.[N].modified_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  issues.[N].modified_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  issues.[N].created_date
    string    **参数解释：** 
    工作项创建时间。
    **取值范围：** 
    不涉及。
  issues.[N].category
    string    **参数解释：** 
    工作项类型。
    **取值范围：** 
    - 系统设备类项目：RR/SF/IR/SR/AR/Task/Bug。
    - 独立软件类项目：RR/SF/IR/US/Task/Bug。
    - 云服务类项目：RR/Epic/FE/US/Task/Bug。
  issues.[N].collaborative_status.[N]
    array<string>    **参数解释：** 
    研发需求协同需求状态。
    **取值范围：** 
    不涉及。
  issues.[N].project.id
    string    **参数解释：** 
    项目空间的唯一Id。
    **取值范围：** 
    不涉及。
  issues.[N].project.name
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].project.title
    string    **参数解释：** 
    项目空间名称。
    **取值范围：** 
    不涉及。
  issues.[N].project.project_id
    string    **参数解释：** 
    项目空间对应的32位UUId。
    **取值范围：** 
    不涉及。
  issues.[N].project.parent_id
    string    **参数解释：** 
    项目空间的父项目空间Id，仅在项目群中使用。
    **取值范围：** 
    不涉及。
  issues.[N].project.category
    string    **参数解释：** 
    项目空间类型。
    **取值范围：** 
    -  Project：项目
    - Group：项目群
  issues.[N].project.created_by
    string    **参数解释：** 
    项目空间创建人Id。
    **取值范围：** 
    不涉及。
  issues.[N].project.model_id
    string    **参数解释：** 
    项目空间对应的模型Id。
    **取值范围：** 
    不涉及。
    - 10001：系统设备类
    - 10002：独立软件类
    - 10003：自营软件/云服务类
  issues.[N].activate_times
    string    **参数解释：** 
    激活次数。Bug激活时自动赋值。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].baseline.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].business_domain.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].children
    string    **参数解释：** 
    子工作项Id，多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].collaborative_history
    string    **参数解释：** 
    协同需求的状态变化历史记录，内容为Json字符串。
    **取值范围：** 
    不涉及。
  issues.[N].collaboratives
    string    **参数解释：** 
    协同需求中的记录Id。
    **取值范围：** 
    不涉及。
  issues.[N].convolution_actual_hours
    string    **参数解释：** 
    卷积实际工时。父工作项中将子工作项/协同工作项的实际工时卷积得到。
    **取值范围：** 
    不涉及。
  issues.[N].convolution_plan_hours
    string    **参数解释：** 
    卷积计划工时。父工作项中将子工作项/协同工作项的计划工时卷积得到。
    **取值范围：** 
    不涉及。
  issues.[N].develop_owner
    string    **参数解释：** 
    开发责任人。通常用于“开发”状态节点责任人。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].done_ratio.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].expected_repair_date
    string    **参数解释：** 
    期望修复时间。
    **取值范围：** 
    不涉及。
  issues.[N].feature2ir
    string    **参数解释：** 
    SF的子IR的id。多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].feature_set.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].found_env.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].found_iteration.id
    string    **参数解释：**
    id（发布、迭代、里程碑的id）
    **取值范围：**
    不涉及
  issues.[N].found_iteration.title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  issues.[N].found_iteration.category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  issues.[N].found_iteration.description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  issues.[N].found_iteration.state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布
    - 作废：软删除后的发布，可在回收站恢复
    - 删除：彻底删除后的发布，无法恢复
  issues.[N].found_iteration.status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  issues.[N].found_iteration.created_by
    string    **参数解释：**
    创建人Id
    **取值范围：**
    不涉及
  issues.[N].found_iteration.modified_by
    string    **参数解释：**
    最近更新人Id
    **取值范围：**
    不涉及
  issues.[N].found_iteration.plan_start_date
    string    **参数解释：**
    计划开始时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].found_iteration.plan_end_date
    string    **参数解释：**
    计划完成时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].found_iteration.created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  issues.[N].found_iteration.parent_id
    string    **参数解释：**
    父工作项id
    **取值范围：**
    不涉及
  issues.[N].found_iteration.baseline
    string    **参数解释：**
    基线状态，枚举类型
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - baseline-reviewing：基线评审中
  issues.[N].found_iteration.workload
    string    **参数解释：**
    预估工作量
    **取值范围：**
    不涉及
  issues.[N].found_iteration.owner
    string    **参数解释：**
    责任人ID
    **取值范围：**
    不涉及
  issues.[N].found_pi.id
    string    **参数解释：**
    id（发布、迭代、里程碑的id）
    **取值范围：**
    不涉及
  issues.[N].found_pi.title
    string    **参数解释：**
    标题
    **取值范围：**
    不涉及
  issues.[N].found_pi.category
    string    **参数解释：**
    分类，枚举类型
    **取值范围：**
    - PI：发布
    - Iteration：迭代
    - PlanMilestone：里程碑
  issues.[N].found_pi.description
    string    **参数解释：**
    描述
    **取值范围：**
    不涉及
  issues.[N].found_pi.state
    string    **参数解释：**
    作废标识，枚举类型。
    **取值范围：**
    - 正在工作：可正常操作的发布
    - 作废：软删除后的发布，可在回收站恢复
    - 删除：彻底删除后的发布，无法恢复
  issues.[N].found_pi.status
    string    **参数解释：**
    发布/迭代的状态，枚举类型。
    **取值范围：**
    - planned：发布/计划未开始
    - going：发布/计划进行中
    - ended：发布/计划已结束
  issues.[N].found_pi.created_by
    string    **参数解释：**
    创建人Id
    **取值范围：**
    不涉及
  issues.[N].found_pi.modified_by
    string    **参数解释：**
    最近更新人Id
    **取值范围：**
    不涉及
  issues.[N].found_pi.plan_start_date
    string    **参数解释：**
    计划开始时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].found_pi.plan_end_date
    string    **参数解释：**
    计划完成时间，"yyyy-MM-dd"格式
    **取值范围：**
    不涉及
  issues.[N].found_pi.created_date
    integer    **参数解释：**
    创建时间，unix时间戳，单位：毫秒
    **取值范围：**
    不涉及
  issues.[N].found_pi.parent_id
    string    **参数解释：**
    父工作项id
    **取值范围：**
    不涉及
  issues.[N].found_pi.baseline
    string    **参数解释：**
    基线状态，枚举类型
    **取值范围：**
    - baselined：已基线
    - unbaseline：未基线
    - baseline-reviewing：基线评审中
  issues.[N].found_pi.workload
    string    **参数解释：**
    预估工作量
    **取值范围：**
    不涉及
  issues.[N].found_pi.owner
    string    **参数解释：**
    责任人ID
    **取值范围：**
    不涉及
  issues.[N].function_scene
    string    **参数解释：** 
    功能场景。
    **取值范围：** 
    不涉及。
  issues.[N].ir2feature
    string    **参数解释：** 
    IR关联的SF的Id，一个IR仅能关联一个SF。
    **取值范围：** 
    不涉及。
  issues.[N].ir2rr
    string    **参数解释：** 
    IR关联父RR的Id，多值使用英文逗号分隔。
    **取值范围：** 
    不涉及。
  issues.[N].issue_opinion_id
    string    **参数解释：** 
    工作项关联的决策意见Id。
    **取值范围：** 
    不涉及。
  issues.[N].issue_review_id
    string    **参数解释：** 
    工作项关联的评审意见Id。
    **取值范围：** 
    不涉及。
  issues.[N].module.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].module.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].module.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].module.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].module.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].module.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].module.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].module.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].module.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].need_break.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].need_develop.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].no_break_reason
    string    **参数解释：** 
    无需分解原因。
    **取值范围：** 
    不涉及。
  issues.[N].no_develop_reason
    string    **参数解释：** 
    无需开发原因。
    **取值范围：** 
    不涉及。
  issues.[N].order
    string    **参数解释：** 
    优先级顺序。
    **取值范围：** 
    1~100。
  issues.[N].plan_dev_end_date
    string    **参数解释：** 
    计划开发结束时间。通常用于“开发”状态节点，Unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].plan_processing_end_date
    string    **参数解释：** 
    计划处理中结束时间。通常用于“处理中”状态节点，Unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].plan_researchanddevelop_end_date
    string    **参数解释：** 
    计划研发结束时间。通常用于“研发”状态节点，Unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].plan_test_end_date
    string    **参数解释：** 
    计划测试结束时间。通常用于“测试”状态节点，Unix时间戳，单位为毫秒。
    **取值范围：** 
    不涉及。
  issues.[N].position_float
    string    **参数解释：** 
    标识工作项在列表中初始排序位置。
    **取值范围：** 
    不涉及。
  issues.[N].processing_owner
    string    **参数解释：** 
    处理中责任人。通常用于“处理中”状态节点。
    **取值范围：** 
    不涉及。
  issues.[N].reason_analysis
    string    **参数解释：** 
    分析原因。
    **取值范围：** 
    不涉及。
  issues.[N].regression_failure_number
    string    **参数解释：** 
    回归不通过次数。缺陷测试不通过时自动赋值。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].related_network_security.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].repair_solution
    string    **参数解释：** 
    修复方案。常用于修复缺陷时。
    **取值范围：** 
    不涉及。
  issues.[N].researchanddevelop_owner
    string    **参数解释：** 
    研发责任人。通常用于“研发”状态节点。
    **取值范围：** 
    不涉及。
  issues.[N].severity.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].severity.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].severity.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].severity.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].severity.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].severity.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].severity.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].severity.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].severity.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].sys_activation_reason
    string    **参数解释：** 
    严重程度。
    **取值范围：** 
    不涉及。
  issues.[N].sys_no_repair_reason
    string    **参数解释：** 
    无需修复原因。通常用于在缺陷无需修复时。
    **取值范围：** 
    不涉及。
  issues.[N].test_failures_times
    string    **参数解释：** 
    测试不通过次数。
    **取值范围：** 
    不涉及。
  issues.[N].test_owner
    string    **参数解释：** 
    测试责任人。通常用于“测试”状态节点。
    **取值范围：** 
    不涉及。
  issues.[N].test_report
    string    **参数解释：** 
    测试报告。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.id
    string    **参数解释：** 
    选项Id。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.display_value
    string    **参数解释：** 
    选项名称。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.value
    string    **参数解释：** 
    选项的唯一标识，自定义的选项id和value相同。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.code
    string    **参数解释：** 
    选项code。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.value_py
    string    **参数解释：** 
    选项名称的中文拼音首字母。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.sequence
    integer    **参数解释：** 
    选项在选项列表中的排序。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.level
    integer    **参数解释：** 
    层级选项的分层标识，单选列表和多选列表值都为1，层级字段按照层级依次为1,2,3,4。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.domain_id
    string    **参数解释：** 
    选项所在的项目空间Id。
    **取值范围：** 
    不涉及。
  issues.[N].val_feature.belong_definition_type
    string    **参数解释：** 
    选项归属的定义级别。1,2,3为系统级，4为租户自定义，5为项目自定义。
    **取值范围：** 
    不涉及。
  issues.[N].workitem2ganttchart
    string    **参数解释：** 
    工作项关联的甘特图Id。
    **取值范围：** 
    不涉及。
  issues.[N].workitem2mindmap
    string    **参数解释：** 
    工作项关联的思维导图Id。
    **取值范围：** 
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "200",
  "issues": [
    {
      "assignee": {
        "domain_id": "4e919d73499648e3b0292cd3cbef806a",
        "nick_name": "fortest1-devuc",
        "role_alias_name": "Project manager,Project admin",
        "role_code": "Project manager,project_admin",
        "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
        "role_name": "项目经理,项目管理员",
        "user_id": "a360371833bf4c558f796fd707b44daf",
        "user_name": "devcloud_devcloud_xxx_01"
      },
      "baseline": {
        "belong_definition_type": "5",
        "code": "baselined",
        "display_value": "已基线",
        "domain_id": "1145370089831313408",
        "field_id": "10106",
        "id": "1145370090379583505",
        "level": 1,
        "sequence": 2,
        "value": "baselined",
        "value_py": "baselined"
      },
      "break_status": {
        "belong_definition_type": "5",
        "code": "undecomposed",
        "display_value": "未分解",
        "domain_id": "1145370089831313408",
        "field_id": "10253",
        "id": "1145370090379583513",
        "level": 1,
        "sequence": 2,
        "value": "undecomposed",
        "value_py": "undecomposed"
      },
      "business_domain": {
        "belong_definition_type": "5",
        "code": "software",
        "display_value": "软件",
        "domain_id": "1145370089831313408",
        "field_id": "10024",
        "id": "1169667958654611460",
        "level": 1,
        "sequence": 0,
        "value": "software",
        "value_py": "rj"
      },
      "cascade_delete": "none",
      "category": "IR",
      "change_status": {
        "belong_definition_type": "5",
        "code": "change-reviewing",
        "display_value": "变更评审中",
        "domain_id": "1145370089831313408",
        "field_id": "10350",
        "id": "1145370090379583497",
        "level": 1,
        "sequence": 2,
        "value": "change-reviewing",
        "value_py": "change-reviewing"
      },
      "children": "1222557368042950656",
      "collaborative_history": "{\"down_domain_title\":\"IPD-bugfix-M1-250626-改名测试-0123\",\"up_domain_id\":\"1145370089831313408\",\"up_domain_title\":\"IPD-bugfix-M1-0627追溯图谱\",\"down_domain_id\":\"1145014431101530113\",\"newStatusCode\":\"Receiving\",\"operatorName\":\"修改昵称测试4\",\"operatorId\":\"a360371833bf4c558f796fd707b44daf\",\"oldStatusCode\":\"Received\"}",
      "collaborative_status": [
        {
          "background": "rgba(252,247,228,1)",
          "code": "COLLABORATION_STATUS_DOWNSTREAM",
          "color": "#fa9841",
          "direction": "right",
          "display_value": "协同下发",
          "id": 3
        }
      ],
      "collaboratives": "1223032005772218368",
      "created_by": {
        "domain_id": "4e919d73499648e3b0292cd3cbef806a",
        "nick_name": "fortest1-devuc",
        "role_alias_name": "Project manager,Project admin",
        "role_code": "Project manager,project_admin",
        "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
        "role_name": "项目经理,项目管理员",
        "user_id": "a360371833bf4c558f796fd707b44daf",
        "user_name": "devcloud_devcloud_xxx_01"
      },
      "created_date": "1769241266661",
      "description": "\u003cp\u003e111aaaa\u003c/p\u003e\u003cp\u003e\u003cimg src=\"/api/ipdproject/openapi/v1/projects/de7115f62a96485b8ceaac6e68c701c4/imgs/fa78cd38cb3e42c591ce04b9460612f0.png\" image-id=\"img0\" devui-editorx-image=\"true\" style=\"vertical-align: baseline;\"\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003eazzz\u003c/p\u003e\u003cimg data-src=\"/api/ipdproject/v1/projects/de7115f62a96485b8ceaac6e68c701c4/imgs/9df3ae8dd3e24c6386fcc0786ce51dcd.jpg\" src=\"/api/ipdproject/v1/projects/de7115f62a96485b8ceaac6e68c701c4/imgs/9df3ae8dd3e24c6386fcc0786ce51dcd.jpg\" data-image-id=\"\" devui-editorx-image=\"true\" style=\"vertical-align: baseline;\"\u003e\u003cimg data-src=\"/api/ipdproject/v1/projects/de7115f62a96485b8ceaac6e68c701c4/imgs/466c911d31f54e69bf23e8a38fafae8f.jpg\" src=\"/api/ipdproject/v1/projects/de7115f62a96485b8ceaac6e68c701c4/imgs/466c911d31f54e69bf23e8a38fafae8f.jpg\" data-image-id=\"\" devui-editorx-image=\"true\" style=\"vertical-align: baseline;\"\u003e",
      "domain_id": {
        "category": "Project",
        "category_template_id": "10001",
        "children": [],
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "feature_template_id": "10001",
        "id": "1145370089831313408",
        "is_locked": false,
        "is_managed_by_tenant": false,
        "model_id": "10001",
        "name": "IPD-bugfix-M1-0627追溯图谱",
        "project_id": "de7115f62a96485b8ceaac6e68c701c4",
        "project_template_id": "10001",
        "title": "IPD-bugfix-M1-0627追溯图谱"
      },
      "id": "1221849688798175233",
      "ir2feature": "",
      "ir2rr": "",
      "link": "",
      "modified_by": {
        "domain_id": "4e919d73499648e3b0292cd3cbef806a",
        "nick_name": "fortest1-devuc",
        "role_alias_name": "Project manager,Project admin",
        "role_code": "Project manager,project_admin",
        "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
        "role_name": "项目经理,项目管理员",
        "user_id": "a360371833bf4c558f796fd707b44daf",
        "user_name": "devcloud_devcloud_xxx_01"
      },
      "modified_date": "1774271227432",
      "need_break": {
        "belong_definition_type": "5",
        "code": "yes",
        "display_value": "是",
        "domain_id": "1145370089831313408",
        "field_id": "10164",
        "id": "1145370090383777806",
        "level": 1,
        "sequence": 1,
        "value": "yes",
        "value_py": "yes"
      },
      "number": "IR20260124145420",
      "parent_id": "",
      "path": "/1221849688798175233",
      "plan_pi": {
        "baseline": "baselined",
        "category": "PI",
        "children": [
          {
            "category": "Iteration",
            "children": [],
            "created_by": "a360371833bf4c558f796fd707b44daf",
            "created_date": "1751007696000",
            "display_value": "S11",
            "domain_id": "1145370089831313408",
            "id": "1145372554479521793",
            "modified_by": "a360371833bf4c558f796fd707b44daf",
            "modified_date": "1768811839251",
            "origin_id": "1145372554479521793",
            "owner": "a360371833bf4c558f796fd707b44daf",
            "parent_id": "1145370903077498880",
            "plan_end_date": "1751644799999",
            "plan_start_date": "1750953600000",
            "state": "正在工作",
            "status": "going",
            "title": "S11",
            "type": "plan"
          },
          {
            "baseline": "baselined",
            "category": "Iteration",
            "children": [],
            "created_by": "a360371833bf4c558f796fd707b44daf",
            "created_date": "1761879626862",
            "display_value": "S-已基线",
            "domain_id": "1145370089831313408",
            "id": "1190972733488144385",
            "modified_by": "a360371833bf4c558f796fd707b44daf",
            "modified_date": "1761897680953",
            "origin_id": "1190972733488144385",
            "owner": "a360371833bf4c558f796fd707b44daf",
            "parent_id": "1145370903077498880",
            "plan_end_date": "1752249599999",
            "plan_start_date": "1750953600000",
            "state": "正在工作",
            "status": "going",
            "title": "S-已基线",
            "type": "plan"
          }
        ],
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1751007303000",
        "description": "换个修改方式",
        "display_value": "R111",
        "domain_id": "1145370089831313408",
        "id": "1145370903077498880",
        "modified_by": "a360371833bf4c558f796fd707b44daf",
        "modified_date": "1773458839243",
        "origin_id": "1145370903077498880",
        "owner": "a360371833bf4c558f796fd707b44daf",
        "plan_end_date": "1752249599999",
        "plan_start_date": "1750953600000",
        "state": "正在工作",
        "status": "going",
        "title": "R111",
        "type": "plan"
      },
      "position_float": "9999999853.1995240000",
      "priority": {
        "belong_definition_type": "5",
        "code": "高",
        "display_value": "高",
        "domain_id": "1145370089831313408",
        "field_id": "10042",
        "id": "1145370090379583509",
        "level": 1,
        "sequence": 1,
        "value": "高",
        "value_py": "3"
      },
      "region": "xx-xx-xx",
      "related_network_security": {
        "belong_definition_type": "5",
        "code": "no",
        "display_value": "否",
        "domain_id": "1145370089831313408",
        "field_id": "10258",
        "id": "1145370090379583493",
        "level": 1,
        "sequence": 2,
        "value": "no",
        "value_py": "no"
      },
      "setup": true,
      "state": "正在工作",
      "status": {
        "belong_definition_type": 3,
        "belonging": "START",
        "code": "Start",
        "definition_type": "5",
        "display_value": "初始",
        "id": "1145370090404749335",
        "linkage_node_fields": false,
        "name": "初始"
      },
      "status_modified_date": "1769241266759",
      "stay_days": 41,
      "submitted_by": [
        {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "nick_name": "fortest1-devuc",
          "role_alias_name": "Project manager,Project admin",
          "role_code": "Project manager,project_admin",
          "role_id": "64a130fe0a4b4bb4921768a5b327a30a,66dcdb43ec68486190d48d65d853fb3b",
          "role_name": "项目经理,项目管理员",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01"
        }
      ],
      "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
      "title": "IR-附件名超长",
      "type": "requirement"
    }
  ],
  "message": "success"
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
