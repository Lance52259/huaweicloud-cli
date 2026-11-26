# ShowServerlessVulStatistics

查看serverless漏洞统计数据

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/serverless/vulnerability/statistics`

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
hcloud HSS ShowServerlessVulStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_app_vul_num
    integer    **参数解释**:
    应用漏洞总数
    **取值范围**:
    最小值0，最大值2147483647
  high_risky_app_vul
    integer    **参数解释**:
    高风险应用漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  total_linux_vul_num
    integer    **参数解释**:
    linux漏洞总数
    **取值范围**:
    最小值0，最大值2147483647
  high_risky_linux_vul
    integer    **参数解释**:
    高风险应用漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  risky_pod_num
    integer    **参数解释**:
    存在漏洞的实例数
    **取值范围**:
    最小值0，最大值2147483647
  total_scan_num
    integer    **参数解释**:
    累计手动漏洞扫描次数
    **取值范围**:
    最小值0，最大值2147483647
  last_update_time
    integer    **参数解释**:
    最近检测时间
    **取值范围**:
    最小值0，最大值4071095999000
  scanning_task_num
    integer    **参数解释**:
    正在扫描数
    **取值范围**:
    最小值0，最大值4071095999000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "high_risky_app_vul": 2,
  "high_risky_linux_vul": 1,
  "last_update_time": 1743523207894,
  "risky_pod_num": 1,
  "scanning_task_num": 0,
  "total_app_vul_num": 2,
  "total_linux_vul_num": 3,
  "total_scan_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
