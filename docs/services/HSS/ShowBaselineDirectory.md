# ShowBaselineDirectory

查询基线检测策略的基线目录信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/security-checks/directory`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --select_type
    required    string    query    **参数解释**
    决定目录结构的顺序
    **约束限制**
    不涉及
    **取值范围**
    - check_type : 二级目录为基线名称
    - tag        : 二级目录为检查项的类型
    
    **默认取值**
    不涉及
  --support_os
    required    string    query    **参数解释**
    基线检查的操作系统
    **约束限制**
    不涉及
    **取值范围**
    - Linux
    - Windows
    
    **默认取值**
    Linux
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
  --group_id
    optional    string    query    **参数解释**
    展示该策略组选中哪些检查项
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-64位
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowBaselineDirectory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowBaselineDirectory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_id": "value",
    "select_type": "value",
    "support_os": "value"
  }
}
```

```bash
hcloud HSS ShowBaselineDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_condition.type
    string    **参数解释**：
    定时任务类型
    **取值范围**：
    - fixed_weekday : 固定工作日
  task_condition.day_of_week.[N]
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
  task_condition.hour
    integer    **参数解释**：
    在此参数表示的小时触发定时任务
    **取值范围**：
    最小值0，最大值23
  task_condition.minute
    integer    **参数解释**：
    在此参数表示的分钟触发定时任务
    **取值范围**：
    最小值0，最大值59
  task_condition.random_offset
    integer    **参数解释**：
    随机偏移时间
    **取值范围**：
    最小值0，最大值7200
  baseline_directory_list.[N].type
    string    根据select_type不同的值，得到不同的含义
    - 当select_type为check_type，该字段代表check_type（基线的名称）
    - 当select_type为tag，该字段代表tag（基线检查项的类型）
  baseline_directory_list.[N].standard
    string    标准类型，包含如下:
      - cn_standard : 等保合规标准
      - hw_standard : 云安全实践标准
      - cis_standard : 通用安全标准
  baseline_directory_list.[N].data_list.[N].name
    string    根据select_type不同的值，得到不同的含义
    - 当select_type为check_type，该字段代表tag（基线检查项的类型）
    - 当select_type为tag，该字段代表check_type（基线的名称）
  baseline_directory_list.[N].data_list.[N].enable
    boolean    该项是否被选中
  pwd_directory_list.[N].tag
    string    弱口令及口令复杂度一级标签，包含如下:
      - weakpwd_pwdcomplexity : 弱口令及口令复杂度检测
      - weakpwd               : 弱口令检测
  pwd_directory_list.[N].sub_tag
    string    口令检查包含子标签，包含如下:
      - weak_pwd : 经典弱口令检测
      - pwd_complexity : 口令复杂度策略检
  pwd_directory_list.[N].checked
    boolean    **参数解释**
    该项是否被选中
    **取值范围**
    - true : 被选中
    - false: 未被选中
  pwd_directory_list.[N].key
    string    表示目录中的唯一值:
      - weak_pwd : 经典弱口令检测
      - pwd_complexity : 口令复杂度策略检测
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "baseline_directory_list": [
    {
      "data_list": [
        {
          "enable": true,
          "name": "访问控制"
        },
        {
          "enable": true,
          "name": "服务部署"
        }
      ],
      "standard": "cn_standard",
      "type": "SSH"
    },
    {
      "data_list": [
        {
          "enable": true,
          "name": "访问控制"
        },
        {
          "enable": true,
          "name": "服务部署"
        }
      ],
      "standard": "hw_standard",
      "type": "Apache"
    }
  ],
  "pwd_directory_list": [
    {
      "checked": true,
      "key": "weak_pwd",
      "sub_tag": "weak_pwd",
      "tag": "weakpwd_pwdcomplexity"
    },
    {
      "checked": true,
      "key": "pwd_complexity",
      "sub_tag": "pwd_complexity",
      "tag": "weakpwd_pwdcomplexity"
    }
  ],
  "task_condition": {
    "day_of_week": [
      "mon",
      "sun"
    ],
    "hour": 4,
    "minute": 0,
    "random_offset": 3600,
    "type": "fixed_weekday"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
