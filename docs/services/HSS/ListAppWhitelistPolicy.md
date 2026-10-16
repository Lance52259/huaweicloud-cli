# ListAppWhitelistPolicy

查询进程白名单策略列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/policy`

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
  --intercept
    optional    boolean    query    **参数解释**：
    是否开启阻断
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    不涉及
  --learning_status
    optional    string    query    **参数解释**：
    策略学习状态
    **约束限制**:
    不涉及
    **取值范围**:
    - effecting：学习完成，策略生效
    - learned：学习完成，待确认
    - learning：学习中
    - pause：暂停
    - abnormal：学习异常
    
    **默认取值**:
    不涉及
  --policy_name
    optional    string    query    策略名称
  --policy_type
    optional    string    query    **参数解释**：
    进程白名单策略类型
    **约束限制**:
    不涉及
    **取值范围**:
    - block：日常运营模式
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAppWhitelistPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAppWhitelistPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "intercept": true,
    "learning_status": "value",
    "limit": 1,
    "offset": 1,
    "policy_name": "value",
    "policy_type": "value"
  }
}
```

```bash
hcloud HSS ListAppWhitelistPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].policy_id
    string    策略ID
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].policy_type
    string    **参数解释**：
    进程白名单策略类型
    **取值范围**:
    - block：日常运营模式
  data_list.[N].learning_status
    string    **参数解释**：
    学习状态
    **约束限制**:
    不涉及
    **取值范围**:
    - effecting：学习完成，策略生效
    - learned：学习完成，待确认
    - learning：学习中
    - pause：暂停
    - abnormal：学习异常
    **默认取值**:
    不涉及
  data_list.[N].learning_days
    integer    **参数解释**:
    策略学习天数
    **取值范围**:
    最小值3，最大值30
  data_list.[N].specified_dir
    boolean    **参数解释**：
    是否指定学习目录
    **约束限制**：
    不涉及
    **取值范围**:
    - true：是
    - false：否
    **默认取值**：
    不涉及
  data_list.[N].dir_list.[N]
    array<string>    监控目录列表
  data_list.[N].file_extension_list.[N]
    array<string>    监控文件后缀名列表
  data_list.[N].intercept
    boolean    **参数解释**：
    是否开启阻断
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].auto_detect
    boolean    **参数解释**：
    是否自动开启检测
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].not_effect_host_num
    integer    **参数解释**:
    学习完成策略未生效主机数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].effect_host_num
    integer    **参数解释**:
    学习完成策略已生效主机数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].trust_num
    integer    **参数解释**:
    识别可信进程数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].suspicious_num
    integer    **参数解释**:
    识别可疑进程数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].malicious_num
    integer    **参数解释**:
    识别恶意进程数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].unknown_num
    integer    **参数解释**:
    识别未知进程数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].abnormal_info_list.[N].abnormal_type
    integer    异常类型
  data_list.[N].abnormal_info_list.[N].abnormal_description
    string    异常描述
  data_list.[N].auto_confirm
    boolean    **参数解释**：
    是否自动确认学习结果
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].default_policy
    boolean    **参数解释**：
    默认进程白名单策略
    **取值范围**:
    - true：是
    - false：否
  data_list.[N].host_id_list.[N]
    array<string>    主机id集合
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "abnormal_info_list": [
        {
          "abnormal_description": "异常描述",
          "abnormal_type": 10
        }
      ],
      "auto_confirm": true,
      "auto_detect": true,
      "default_policy": false,
      "dir_list": [
        "/opt"
      ],
      "effect_host_num": 0,
      "file_extension_list": [
        ".txt"
      ],
      "host_id_list": [
        "a241d890-34cb-4747-bce8-2a5f35df67bd"
      ],
      "intercept": false,
      "learning_days": 7,
      "learning_status": "learning",
      "malicious_num": 0,
      "not_effect_host_num": 1,
      "policy_id": "e208b***-f2e8-48bf-a9fe-a8******d900",
      "policy_name": "app_whitelist_20250117161121",
      "policy_type": "block",
      "specified_dir": false,
      "suspicious_num": 0,
      "trust_num": 0,
      "unknown_num": 0
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
