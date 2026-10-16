# ListSecurityCheckPolicyGroup

查询配置检测策略组列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/security-checks/policy-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ListSecurityCheckPolicyGroup --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    配置检测总数
    **取值范围**
    取值0-1000000
  data_list.[N].group_id
    string    **参数解释**
    策略组ID
    **取值范围**
    字符长度1-64位
  data_list.[N].group_name
    string    **参数解释**
    策略组名称
    **取值范围**
    字符长度1-256位
  data_list.[N].check_rule_num
    integer    **参数解释**
    基线检测项（检测规则）数量
    **取值范围**
    取值1-10000
  data_list.[N].host_num
    integer    **参数解释**
    应用服务器数量
    **取值范围**
    取值0-1000000
  data_list.[N].deletable
    boolean    **参数解释**
    是否支持删除
    **取值范围**
    - true：支持
    - false：不支持
  data_list.[N].default_group
    boolean    **参数解释**
    是否默认策略组
    **取值范围**
    - true：是
    - false：否
  data_list.[N].support_os
    string    **参数解释**
    策略支持的操作系统类型
    **取值范围**
    - Linux：linux系统
    - Windows：windows系统
  data_list.[N].policy_info.content
    string    **参数解释**:
    策略详情
    **取值范围**:
    最小值0，最大值10241
  data_list.[N].weak_pwd_policy_info.content
    string    **参数解释**:
    策略详情
    **取值范围**:
    最小值0，最大值10241
  data_list.[N].agent_id_list.[N]
    array<string>    **参数解释**
    应用的主机的agentID列表
    **取值范围**
    字符串大小范围20-64
  data_list.[N].task_condition.type
    string    **参数解释**：
    定时任务类型
    **取值范围**：
    - fixed_weekday : 固定工作日
  data_list.[N].task_condition.day_of_week.[N]
    array<string>    **参数解释**：
    周几触发
    **取值范围**：
    - sun : 周日
    - mon : 周一
    - tus : 周二
    - wen : 周三
    - thu : 周四
    - fri : 周五
    - sat : 周六
  data_list.[N].task_condition.hour
    integer    **参数解释**：
    在此参数表示的小时触发定时任务
    **取值范围**：
    最小值0，最大值23
  data_list.[N].task_condition.minute
    integer    **参数解释**：
    在此参数表示的分钟触发定时任务
    **取值范围**：
    最小值0，最大值59
  data_list.[N].task_condition.random_offset
    integer    **参数解释**：
    随机偏移时间
    **取值范围**：
    最小值0，最大值7200
  data_list.[N].detection_period
    string    **参数解释**
    检测周期
    **取值范围**
    字符串大小范围1-128
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "check_rule_num": 1,
      "default_group": false,
      "deletable": true,
      "group_id": "cfc8b66a-4b3b-42fa-bd94-cd6eacbafc42",
      "group_name": "复制windows",
      "host_num": 0,
      "policy_info": {
        "content": "xxx"
      },
      "support_os": "Windows"
    }
  ],
  "total_num": 1004
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
