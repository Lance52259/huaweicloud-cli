# ListRulesets

根据项目ID、语言等条件查询规则集列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rulesets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    规则集类别
    
    '0只查询系统规则集，1只查询当前用户自定义规则集，2只查询其他用户自定义规则集，'0,1,2'或''查所有'
  --limit
    optional    integer    query    每页显示的数量
  --offset
    optional    integer    query    分页索引，偏移量
```

## 请求示例

```bash
hcloud CodeArtsCheck ListRulesets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info.[N].template_id
    string    规则集id
  info.[N].language
    string    规则集语言
  info.[N].template_name
    string    规则集名称
  info.[N].creator_id
    string    创建人ID
  info.[N].creator_name
    string    创建人名称
  info.[N].template_create_time
    string    创建人时间
  info.[N].is_used
    string    使用状态1使用中，0空闲中
  info.[N].rule_ids
    string    规则集包含的规则id
  info.[N].is_default
    string    是否该语言默认规则集，0不是，1是
  info.[N].is_devcloud_project_default
    string    是否是项目下语言默认规则集，0不是，1是
  info.[N].is_default_template
    string    是否是系统规则集，0不是，1是
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info": [
    {
      "creator_id": "ae161856f2604229ae12056478a7919f",
      "creator_name": "杨老板",
      "is_default": "0",
      "is_default_template": "1",
      "is_devcloud_project_default": "0",
      "is_used": "0",
      "language": "Java",
      "rule_ids": "",
      "template_create_time": "2021-10-21T02:14:55Z",
      "template_id": "9698e0cb9d2441c3bd8cec5f8641696e",
      "template_name": "test1111"
    },
    {
      "creator_id": "ae161856f2604229ae12056478a7919f",
      "creator_name": "杨老板",
      "is_default": "0",
      "is_default_template": "1",
      "is_devcloud_project_default": "1",
      "is_used": "1",
      "language": "cpp",
      "rule_ids": "11152,11153,11154,11155",
      "template_create_time": "2021-10-21T02:14:55Z",
      "template_id": "9698e0cb9d2441c3bd8cec5f8641696e",
      "template_name": "test222"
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
