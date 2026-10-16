# ListValueList

查询引用表列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/valuelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    optional    string    query    引用表名称
  --page
    optional    integer    query    分页查询时，返回第几页数据。默认值为1，表示返回第1页数据。
  --pagesize
    optional    integer    query    分页查询时，每页包含多少条结果。范围-1-100，默认值为-1，表示查询全部结果。
```

## 请求示例

```bash
hcloud WAF ListValueList --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    引用表条数
  items.[N].id
    string    引用表id
  items.[N].name
    string    引用表名称
  items.[N].type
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
  items.[N].timestamp
    integer    引用表时间戳
  items.[N].values.[N]
    array<string>    引用表的值
  items.[N].producer
    integer    引用表来源，1代表用户创建，其它值代表modulleX自动生成
  items.[N].description
    string    引用表描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "demo",
      "id": "3b03be27a40b45d3b21fe28a351e2021",
      "name": "ip_list848",
      "producer": 1,
      "timestamp": 1650421866870,
      "type": "ip",
      "values": [
        "100.100.100.125"
      ]
    }
  ],
  "total": 1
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
