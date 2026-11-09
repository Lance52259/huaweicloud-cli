# ApplyDomainTemplate

应用域名模板。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/templates/{{tml_id}}/apply`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tml_id
    required    string    path    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --resources
    optional    string    body    **参数解释：**
    域名列表，多个域名使用逗号分隔
    **约束限制：**
    不涉及
    **取值范围：**
    单次最多应用50个域名
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN ApplyDomainTemplate/v2 --cli-profile=profileName --tml_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    操作ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    string    **参数解释：**
    应用模板状态（任务粒度）
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  detail.[N].status
    string    **参数解释：**
    应用模板状态（域名粒度）
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  detail.[N].domain_name
    string    **参数解释：**
    域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  detail.[N].error_msg
    string    **参数解释：**
    错误信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail": [
    {
      "domain_name": "www.example.com",
      "status": "success"
    }
  ],
  "id": "example********************tmli",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
