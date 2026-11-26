# ShowBackupsStatistics

查询防勒索备份统计信息

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/statistics/backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --last_days
    optional    integer    query    **参数解释**：
    查询最近天数
    **约束限制**：
    不涉及
    **取值范围**：
    取值1-30
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowBackupsStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count_backedup_server
    integer    **参数解释**：
    已备份服务器数量
    **取值范围**：
    最小值0，最大值2147483647
  count_restored_task
    integer    **参数解释**：
    已恢复的备份任务数量
    **取值范围**：
    最小值0，最大值2147483647
  count_used_capacity
    integer    **参数解释**：
    已使用容量
    **取值范围**：
    最小值0，最大值2147483647
  count_total_capacity
    integer    **参数解释**：
    总容量
    **取值范围**：
    最小值0，最大值2147483647
  vault_status
    string    **参数解释**：
    存储库状态
    **取值范围**：
    字符长度0-64位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count_backedup_server": 5,
  "count_restored_task": 3,
  "count_total_capacity": 2048,
  "count_used_capacity": 1024,
  "vault_status": "available"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
