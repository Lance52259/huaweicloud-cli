# ShowAppliedTemplateRecord

查询域名模板应用记录。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/tml-apply-records`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页应用记录的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-10000
    **默认取值：**
    30
  --offset
    optional    integer    query    **参数解释：**
    查询的页码
    **约束限制：**
    不涉及
    **取值范围：**
    0-65535
    **默认取值：**
    0
  --operator_id
    optional    string    query    **参数解释：**
    域名模板操作ID，可以通过本接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_id
    optional    string    query    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_name
    optional    string    query    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "operator_id": "value",
    "tml_id": "value",
    "tml_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "account_id": "example****************accountid",
      "apply_time": 1700000000000,
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "operator_id": "example********************tmlid",
      "resources": [
        {
          "domain_name": "www.example.com",
          "error_msg": "",
          "status": "success"
        }
      ],
      "status": "success",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
