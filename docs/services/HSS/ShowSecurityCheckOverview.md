# ShowSecurityCheckOverview

查询安全体检总览信息，包括风险评分、风险数量、防护主机数量等

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/overview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
hcloud HSS ShowSecurityCheckOverview --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  risk_rating
    integer    **参数解释**:
    风险评分
    **取值范围**:
    最小值0，最大值100
  severity
    string    **参数解释**:
    风险级别
    **取值范围**:
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
  scan_time
    integer    **参数解释**:
    最新检测时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
  host_num
    integer    **参数解释**:
    防护的服务器数量
    **取值范围**:
    最小值0，最大值2000000
  risk_num
    integer    **参数解释**:
    安全风险数量
    **取值范围**:
    最小值0，最大值2147483647
  scheduled_check_status
    boolean    **参数解释**:
    定时体检开启状态
    **取值范围**:
    - true：已开启
    - false：未开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_num": 10,
  "risk_num": 7,
  "risk_rating": 85,
  "scan_time": 1715564800000,
  "scheduled_check_status": true,
  "severity": "High"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
