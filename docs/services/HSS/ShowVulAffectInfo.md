# ShowVulAffectInfo

查询漏洞影响的主机及主机下的漏洞

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/affect-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vul_id
    required    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
  --handle_status
    optional    string    query    **参数解释**:
    漏洞处理状态
    **约束限制**:
    不涉及
    **取值范围**:
    - handled：已处理。
    - unhandled：未处理。
    
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    主机ID，不传时查询该漏洞影响范围内的所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --vul_type
    optional    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：Linux漏洞。
    - windows_vul：Windows漏洞。
    - web_cms：Web-CMS漏洞。
    - app_vul：应用漏洞。
    - urgent_vul：应急漏洞。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowVulAffectInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowVulAffectInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "handle_status": "value",
    "host_id": "value",
    "vul_id": "value",
    "vul_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowVulAffectInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  affect_host_ids.[N]
    array<string>    **参数解释**:
    漏洞影响的主机ID列表
    **取值范围**:
    最小值0，最大值65535
  affect_vul_ids.[N]
    array<string>    **参数解释**:
    主机下的漏洞ID列表
    **取值范围**:
    最小值0，最大值65535
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "affect_host_ids": [
    "eab583a8-ff16-4b7a-aefc-e95ad3a78388"
  ],
  "affect_vul_ids": [
    "EulerOS-SA-2024-1351"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
