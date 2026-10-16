# ShowVulStatics

查询漏洞管理统计数据。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/statistics`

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
hcloud HSS ShowVulStatics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  need_urgent_repair
    integer    **参数解释**:
    需紧急修复的漏洞数
    **取值范围**:
    取值0-2147483647
  unrepair
    integer    **参数解释**:
    未完成修复的漏洞数
    **取值范围**:
    取值0-2147483647
  existed_vul_hosts
    integer    **参数解释**:
    存在漏洞的服务器数
    **取值范围**:
    取值0-2147483647
  today_handle
    integer    **参数解释**:
    今日处理漏洞数
    **取值范围**:
    取值0-2147483647
  all_handle
    integer    **参数解释**:
    累计处理漏洞数
    **取值范围**:
    取值0-2147483647
  supported
    integer    **参数解释**:
    已支持漏洞数
    **取值范围**:
    取值0-2147483647
  vul_library_update_time
    integer    **参数解释**:
    漏洞库更新时间（时间戳，单位为毫秒）
    **取值范围**:
    取值0-9223372036854775807
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_handle": 44,
  "existed_vul_hosts": 33,
  "need_urgent_repair": 22,
  "supported": 78,
  "today_handle": 77,
  "unrepair": 23,
  "vul_library_update_time": 1692170925188
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
