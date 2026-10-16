# ShowAppliedTemplateRecord

查询域名模板应用记录。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/tml-apply-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
