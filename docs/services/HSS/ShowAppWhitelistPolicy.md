# ShowAppWhitelistPolicy

查询进程白名单策略详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/{{policy_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**：
    策略ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
    **默认取值**：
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
hcloud HSS ShowAppWhitelistPolicy --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略ID
  policy_name
    string    策略名称
  policy_type
    string    **参数解释**：
    进程白名单策略类型
    **取值范围**:
    - block：日常运营模式
  intercept
    boolean    **参数解释**：
    是否开启阻断
    **取值范围**:
    - true：是
    - false：否
  update_time
    integer    更新时间，毫秒
  total_num
    integer    **参数解释**:
    进程总数
    **取值范围**:
    最小值0，最大值2147483647
  unconfirmed_num
    integer    **参数解释**:
    待确认进程数
    **取值范围**:
    最小值0，最大值2147483647
  trust_num
    integer    **参数解释**:
    识别可信进程数
    **取值范围**:
    最小值0，最大值2147483647
  suspicious_num
    integer    **参数解释**:
    识别可疑进程数
    **取值范围**:
    最小值0，最大值2147483647
  malicious_num
    integer    **参数解释**:
    识别恶意进程数
    **取值范围**:
    最小值0，最大值2147483647
  unknown_num
    integer    **参数解释**:
    识别未知进程数
    **取值范围**:
    最小值0，最大值2147483647
  auto_apply
    boolean    **参数解释**：
    是否自动应用策略
    **取值范围**:
    - true：是
    - false：否
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_apply": true,
  "intercept": false,
  "malicious_num": 0,
  "policy_id": "5b0ab452-e5d2-473e-a313-23eca885ee28",
  "policy_name": "app_whitelist_h00657476",
  "policy_type": "block",
  "suspicious_num": 0,
  "total_num": 78,
  "trust_num": 78,
  "unconfirmed_num": 0,
  "unknown_num": 0,
  "update_time": 1753189843022
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
