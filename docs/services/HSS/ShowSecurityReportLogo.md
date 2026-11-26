# ShowSecurityReportLogo

获取安全报告logo

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/report/logo`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --logo_type
    required    string    query    **参数解释**:
    logo类型
    **约束限制**:
    必填
    **取值范围**:
    - default：华为logo
    - customize：自定义logo
    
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
  --logo_id
    optional    string    query    **参数解释**:
    logo唯一ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowSecurityReportLogo --cli-profile=profileName --project_id=value --logo_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logo_content
    string    **参数解释**：
    logo文件base64内容
    **取值范围**：
    字符长度32-36位
  logo_name
    string    **参数解释**：
    logo文件名称
    **取值范围**：
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logo_content": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "logo_name": "logo.png"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
