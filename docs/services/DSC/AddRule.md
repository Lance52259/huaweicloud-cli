# AddRule

根据指定的规则名称、规则类型、风险等级、最小匹配次数等参数创建自定义的敏感数据识别规则

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/server/scan/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    body    规则类别，内置规则(BUILT_IN)或自建规则(BUILT_SELF)
  --logic_operator
    required    string    body    逻辑运算符，"AND","OR","REGEX"
  --min_match
    required    integer    body    最小匹配次数
  --risk_level
    required    integer    body    风险等级
  --rule_content
    required    string    body    规则内容
  --rule_name
    required    string    body    规则名称
  --rule_type
    required    string    body    规则类型，关键字(KEYWORD)、正则表达式(REGEX)或自然语言(NLP)
  --id
    optional    string    body    规则ID
  --rule_desc
    optional    string    body    规则描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DSC AddRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC AddRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "BUILT_IN",
    "id": "string",
    "logic_operator": "string",
    "min_match": 0,
    "risk_level": 0,
    "rule_content": "string",
    "rule_desc": "string",
    "rule_name": "string",
    "rule_type": "KEYWORD"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC AddRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    返回消息
  status
    string    返回状态，如'200','400'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
