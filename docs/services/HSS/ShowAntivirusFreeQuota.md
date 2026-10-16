# ShowAntivirusFreeQuota

查询病毒查杀免费扫描次数。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/pay-per-scan/free-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud HSS ShowAntivirusFreeQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  free_quota
    integer    病毒查杀免费扫描次数
  occupied_free_quota
    integer    当前扫描任务占用的免费扫描次数
  antivirus_already_given
    boolean    病毒查杀界面是否已经赠送过免费次数
  antivirus_free_quota
    integer    病毒查杀界面应该赠送的免费次数
  report_already_given
    boolean    月度报告界面是否已经赠送过免费次数
  report_free_quota
    integer    月度报告界面应该赠送的免费次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "antivirus_already_given": true,
  "antivirus_free_quota": 2,
  "free_quota": 1,
  "occupied_free_quota": 0,
  "report_already_given": false,
  "report_free_quota": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
