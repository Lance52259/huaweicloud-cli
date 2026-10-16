# ListRules

根据语言、问题级别等条件查询规则列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的数量
  --offset
    optional    integer    query    分页索引，偏移量
  --rule_languages
    optional    string    query    规则对应的语言
  --rule_severity
    optional    string    query    缺陷等级，0致命，1严重，2一般，3提示
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck ListRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ListRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "rule_languages": "value",
    "rule_severity": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info.[N].rule_set
    string    规则集规范分类
  info.[N].rule_id
    string    规则id
  info.[N].rule_language
    string    规则所属语言
  info.[N].rule_name
    string    规则名称
  info.[N].rule_severity
    string    规则问题级别
  info.[N].rule_tages
    string    规则标签
  info.[N].right_example
    string    正确示例
  info.[N].error_example
    string    错误示例
  info.[N].revise_opinion
    string    修改建议
  info.[N].rule_desc
    string    规则描述
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info": [
    {
      "error_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === b) {  //不规范；比较结果总是false\n  // ...\n}\n\u003c/pre\u003e",
      "revise_opinion": "无",
      "right_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a == b) {\n  // ...\n}\n\u003c/pre\u003e\n\u003cp\u003eor\u003c/p\u003e\n\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === Number(b)) {\n  // ...\n}\n\u003c/pre\u003e",
      "rule_desc": "\u003cp\u003e使用恒等运算符(\u003ccode\u003e===\u003c/code\u003e)比较不同的类型，其结果总是 \u003ccode\u003efalse\u003c/code\u003e 。\u003c/p\u003e",
      "rule_id": "2561",
      "rule_language": "Java",
      "rule_name": "\"=+\"不能用\"+=\"代替",
      "rule_set": "HuaWeiJava",
      "rule_severity": "1",
      "rule_tages": "bug"
    },
    {
      "error_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === b) {  //不规范；比较结果总是false\n  // ...\n}\n\u003c/pre\u003e",
      "revise_opinion": "无",
      "right_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a == b) {\n  // ...\n}\n\u003c/pre\u003e\n\u003cp\u003eor\u003c/p\u003e\n\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === Number(b)) {\n  // ...\n}\n\u003c/pre\u003e",
      "rule_desc": "\u003cp\u003e使用恒等运算符(\u003ccode\u003e===\u003c/code\u003e)比较不同的类型，其结果总是 \u003ccode\u003efalse\u003c/code\u003e 。\u003c/p\u003e",
      "rule_id": "8048",
      "rule_language": "Java",
      "rule_name": "\"Arrays.stream\" should be used for primitive arrays",
      "rule_set": "HuaWeiJava",
      "rule_severity": "1",
      "rule_tages": "performance"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
