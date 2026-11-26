# ShowQuotaHostStatistics

查询主机配额统计信息，包含各版本配额数量、主机数量、即将过期配额数量等。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/quotas/host/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    optional    string    query    **参数解释**:
    计费模式，用于过滤不同计费模式下的配额信息。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-32位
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
hcloud HSS ShowQuotaHostStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_total_num
    integer    **参数解释**:
    主机总数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].version
    string    **参数解释**:
    配额版本
    **取值范围**:
    - hss.version.basic：基础版
    - hss.version.advanced：高级版
    - hss.version.enterprise：企业版
    - hss.version.premium：旗舰版
    - hss.version.container：容器版
    - hss.version.wtp：网页防篡改版
    - hss.version.container_wtp：容器网页防篡改版
  data_list.[N].total_num
    integer    **参数解释**:
    该版本配额总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].about_to_expire_num
    integer    **参数解释**:
    即将过期的配额数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].idle_num
    integer    **参数解释**:
    空闲配额数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_num
    integer    **参数解释**:
    已使用该版本配额的主机数量
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "about_to_expire_num": 1,
      "host_num": 3,
      "idle_num": 2,
      "total_num": 5,
      "version": "hss.version.basic"
    },
    {
      "about_to_expire_num": 0,
      "host_num": 4,
      "idle_num": 1,
      "total_num": 5,
      "version": "hss.version.advanced"
    }
  ],
  "host_total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
