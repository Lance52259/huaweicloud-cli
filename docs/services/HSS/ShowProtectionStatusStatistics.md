# ShowProtectionStatusStatistics

查询当前云负载的防护状态统计信息，包含主机、容器、Serverless的防护情况。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/risk/protection/statistics`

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
hcloud HSS ShowProtectionStatusStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vul_scan_time
    integer    **参数解释**:
    漏洞扫描时间，Unix时间戳格式，单位为毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  av_upgrade_time
    integer    **参数解释**:
    病毒库更新时间，Unix时间戳格式，单位为毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  protection_enabled_list.[N].protect_type
    string    **参数解释**:
    防护类型
    **取值范围**:
    - host：主机
    - container：容器
    - application：应用
    - serverless：Serverless
  data_list.[N].protect_type
    string    **参数解释**:
    防护类型
    **取值范围**:
    - host：主机
    - container：容器
    - application：应用
    - serverless：Serverless
  data_list.[N].total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].unprotected_num
    integer    **参数解释**:
    未防护数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].protected_num
    integer    **参数解释**:
    已防护数，只在serverless类型返回
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].risk_num
    integer    **参数解释**:
    有风险数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].clean_num
    integer    **参数解释**:
    无风险数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "av_upgrade_time": 1730880418578,
  "data_list": [
    {
      "clean_num": 5,
      "protect_type": "host",
      "risk_num": 2,
      "total_num": 10,
      "unprotected_num": 3
    },
    {
      "protect_type": "container",
      "total_num": 5,
      "unprotected_num": 1
    },
    {
      "protect_type": "serverless",
      "protected_num": 2,
      "total_num": 3,
      "unprotected_num": 1
    }
  ],
  "protection_enabled_list": [
    {
      "protect_type": "host"
    }
  ],
  "vul_scan_time": 1730880418578
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
