# ListVulRepairFailedDetail

查询漏洞修复失败信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/{{host_id}}/fail-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    主机ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --vul_id
    required    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
hcloud HSS ListVulRepairFailedDetail --cli-profile=profileName --project_id=value --host_id=value --vul_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].software
    string    **参数解释**:
    软件名称
    **取值范围**:
    字符长度1-512位
  data_list.[N].reason
    string    **参数解释**:
    漏洞修复失败原因详情
    **取值范围**:
    字符长度0-65535位
  data_list.[N].reason_description
    string    **参数解释**:
    漏洞修复失败原因解释说明
    **取值范围**:
    字符长度0-256位
  data_list.[N].reason_describtion
    string    **参数解释**:
    漏洞修复失败原因解释说明，已废弃
    **取值范围**:
    字符长度0-256位
  data_list.[N].reason_solution
    string    **参数解释**:
    解决方式说明
    **取值范围**:
    字符长度0-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "reason": "Cannot download repomd.xml: Cannot download repodata/repomd.xml: All mirrors were tried",
      "reason_solution": "请保证主机可正常访问官方镜像源或其他源",
      "software": "libsepol"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
