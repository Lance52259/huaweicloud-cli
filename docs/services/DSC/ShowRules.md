# ShowRules

查询扫描规则列表，返回扫描规则总数和扫描规则列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/server/scan/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
```

## 请求示例

```bash
hcloud DSC ShowRules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].category
    string    规则类别，内置规则(BUILT_IN)或自建规则(BUILT_SELF)
  rules.[N].delete_allowed
    boolean    是否允许删除
  rules.[N].group_names
    string    相关的规则组
  rules.[N].id
    string    规则ID
  rules.[N].logic_operator
    string    逻辑运算符，"AND","OR","REGEX"
  rules.[N].min_match
    integer    最小匹配次数
  rules.[N].risk_level
    integer    风险等级
  rules.[N].rule_content
    string    规则内容
  rules.[N].rule_desc
    string    规则描述
  rules.[N].rule_name
    string    规则名称
  rules.[N].rule_type
    string    规则类型，关键字(KEYWORD)、正则表达式(REGEX)或自然语言(NLP)
  rules.[N].selected
    boolean    是否可选
  total
    integer    规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "category": "BUILT_SELF",
      "delete_allowed": true,
      "group_names": "xxxx",
      "id": "xxxxxxxxxxxx",
      "logic_operator": "AND",
      "min_match": 1,
      "risk_level": 1,
      "rule_content": "xxxx",
      "rule_desc": "xxxx",
      "rule_name": "xxxx",
      "rule_type": "KEYWORD",
      "selected": true
    }
  ],
  "total": 1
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
