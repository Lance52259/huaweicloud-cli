# ShowSecurityScore

查询总览界面安全评分信息

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/security/score`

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
  --need_cal_score
    optional    integer    query    **参数解释**:
    是否计算分数
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：不计算
    - 1：计算
    
    **默认取值**:
    0
```

## 请求示例

```bash
hcloud HSS ShowSecurityScore --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_risk_num
    integer    **参数解释**:
    安全风险总数
    **取值范围**:
    最小值0，最大值2147483647
  security_score
    number    **参数解释**:
    安全评分
    **取值范围**:
    最小值0，最大值100
  detect_time
    integer    **参数解释**:
    更新时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  free_health_check_total_host_num
    integer    **参数解释**:
    免费体检主机数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detect_time": 1615564800000,
  "free_health_check_total_host_num": 10,
  "security_risk_num": 15,
  "security_score": 85.5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
