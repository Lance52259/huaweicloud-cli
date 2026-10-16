# UpdateValueList

修改引用表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/valuelist/{{valuelistid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --valuelistid
    required    string    path    **参数解释：**
    引用表id，通过查询引用表列表（ListValueList）接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --name
    required    string    body    **参数解释：**
    引用表名称，只能由数字、字母、中划线、下划线和英文句点组成
    **约束限制：**
    长度范围：[1, 256]
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    required    string    body    **参数解释：**
    引用表类型
    **约束限制：**
    不支持修改
    **取值范围：**
     - url
     - params
     - ip
     - cookie
     - referer
     - user-agent
     - header
     - response_code
     - response_header
     - response_body
    **默认取值：**
    不涉及
  --description
    optional    string    body    引用表描述，最长128字符
  --values.[N]
    optional    array<string>    body    引用表的值
```

## 请求示例

1. 执行 `hcloud WAF UpdateValueList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateValueList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value",
    "values": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "valuelistid": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateValueList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    引用表id
  name
    string    引用表名称
  type
    string    **参数解释：**
    引用表类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - params
     - ip
     - cookie
     - referer
     - user-agent
     - header
     - response_code
     - response_header
     - response_body
    
    **默认取值：**
    不涉及
  description
    string    引用表描述
  values.[N]
    array<string>    引用表的值
  producer
    integer    引用表来源：
     - 1:表示来源于用户手动创建
     - 2:表示来源于智能访问控制自动创建
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "demo",
  "id": "63b1d9edf2594743bc7c6ee98527306c",
  "name": "RPmvp0m4",
  "producer": 1,
  "type": "response_code",
  "values": [
    "500"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
