# AddVulWhiteList

添加漏洞白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/white-list`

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
  --rule_type
    required    string    body    **参数解释**:
    白名单规则类型
    **约束限制**:
    不涉及
    **取值范围**:
    - all_host：白名单应用于全部主机
    - specific_host：白名单应用于指定主机
    
    **默认取值**:
    不涉及
  --vul_ids.[N]
    required    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --vul_type
    required    string    body    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    
    **默认取值**:
    不涉及
  --description
    optional    string    body    **参数解释**:
    白名单的描述信息
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-1000
    **默认取值**:
    不涉及
  --host_ids.[N]
    optional    array<string>    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
  --with_ignore
    optional    boolean    body    **参数解释**:
    是否忽略当前已扫描出的漏洞
    **约束限制**:
    不涉及
    **取值范围**:
    - true：忽略
    - false：不忽略
    **默认取值**:
    true
```

## 请求示例

1. 执行 `hcloud HSS AddVulWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddVulWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "host_ids": [
      {}
    ],
    "rule_type": "value",
    "vul_ids": [
      {}
    ],
    "vul_type": "value",
    "with_ignore": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddVulWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
