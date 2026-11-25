# ShowStatistics

统计信息：包含勒索病毒防治开启数量，应用防护开启数量，网页防篡改开启数量，双因子认证开启数量，支持双因子认证开启数量，隔离文件数量，应用进程控制防护服务器数

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/statistics`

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
hcloud HSS ShowStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vault_host_num
    integer    **参数解释**:
    勒索病毒防护开启主机数量
    **取值范围**:
    最小值0，最大值2147483647
  rasp_host_num
    integer    **参数解释**:
    应用防护开启主机数量
    **取值范围**:
    最小值0，最大值2147483647
  wtp_host_num
    integer    **参数解释**:
    网页防篡改开启主机数量
    **取值范围**:
    最小值0，最大值2147483647
  two_factor_host_num
    integer    **参数解释**:
    双因子认证开启主机数量
    **取值范围**:
    最小值0，最大值2147483647
  isolated_file_num
    integer    **参数解释**:
    隔离文件数量
    **取值范围**:
    最小值0，最大值2147483647
  support_two_factor_host_num
    integer    **参数解释**:
    支持开启双因子的主机数量
    **取值范围**:
    最小值0，最大值2147483647
  app_process_host_num
    integer    **参数解释**:
    开启应用进程的主机数量
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_process_host_num": 15,
  "isolated_file_num": 2,
  "rasp_host_num": 5,
  "support_two_factor_host_num": 20,
  "two_factor_host_num": 8,
  "vault_host_num": 10,
  "wtp_host_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
