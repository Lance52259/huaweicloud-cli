# UpdateSecurityCheckPolicyGroup

修改指定配置检测策略信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/security-checks/policy-group/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**:
    配置检测策略组ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小0-128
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
  --agent_id_list.[N]
    optional    array<string>    body    **参数解释**
    应用的主机的agentID列表
    **取值范围**
    字符串大小范围20-64
  --check_rule_num
    optional    integer    body    **参数解释**
    基线检测项（检测规则）数量
    **取值范围**
    取值1-10000
  --default_group
    optional    boolean    body    **参数解释**
    是否默认策略组
    **取值范围**
    - true：是
    - false：否
  --deletable
    optional    boolean    body    **参数解释**
    是否支持删除
    **取值范围**
    - true：支持
    - false：不支持
  --detection_period
    optional    string    body    **参数解释**
    检测周期
    **取值范围**
    字符串大小范围1-128
  --group_id
    optional    string    body    **参数解释**
    策略组ID
    **取值范围**
    字符长度1-64位
  --group_name
    optional    string    body    **参数解释**
    策略组名称
    **取值范围**
    字符长度1-256位
  --host_num
    optional    integer    body    **参数解释**
    应用服务器数量
    **取值范围**
    取值0-1000000
  --policy_info.content
    optional    string    body    **参数解释**:
    策略详情
    **取值范围**:
    最小值0，最大值10241
  --support_os
    optional    string    body    **参数解释**
    策略支持的操作系统类型
    **取值范围**
    - Linux：linux系统
    - Windows：windows系统
  --task_condition.day_of_week.[N]
    optional    array<string>    body    **参数解释**：
    周几触发
    **取值范围**：
    - sun : 周日
    - mon : 周一
    - tus : 周二
    - wen : 周三
    - thu : 周四
    - fri : 周五
    - sat : 周六
  --task_condition.hour
    optional    integer    body    **参数解释**：
    在此参数表示的小时触发定时任务
    **取值范围**：
    最小值0，最大值23
  --task_condition.minute
    optional    integer    body    **参数解释**：
    在此参数表示的分钟触发定时任务
    **取值范围**：
    最小值0，最大值59
  --task_condition.random_offset
    optional    integer    body    **参数解释**：
    随机偏移时间
    **取值范围**：
    最小值0，最大值7200
  --task_condition.type
    optional    string    body    **参数解释**：
    定时任务类型
    **取值范围**：
    - fixed_weekday : 固定工作日
  --weak_pwd_policy_info.content
    optional    string    body    **参数解释**:
    策略详情
    **取值范围**:
    最小值0，最大值10241
```

## 请求示例

1. 执行 `hcloud HSS UpdateSecurityCheckPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateSecurityCheckPolicyGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "check_rule_num": 1,
    "default_group": true,
    "deletable": true,
    "detection_period": "value",
    "group_id": "value",
    "group_name": "value",
    "host_num": 1,
    "policy_info": {
      "content": "value"
    },
    "support_os": "value",
    "task_condition": {
      "day_of_week": [
        {}
      ],
      "hour": 1,
      "minute": 1,
      "random_offset": 1,
      "type": "value"
    },
    "weak_pwd_policy_info": {
      "content": "value"
    }
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateSecurityCheckPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
