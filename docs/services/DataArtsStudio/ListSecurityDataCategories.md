# ListSecurityDataCategories

查询数据分类列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/data-category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## 请求示例

```bash
hcloud DataArtsStudio ListSecurityDataCategories --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    数据分类总的数量
  category_groups.[N].category_id
    string    分类id
  category_groups.[N].category_name
    string    分类名称
  category_groups.[N].description
    string    分类描述
  category_groups.[N].category_level
    integer    分类层级
  category_groups.[N].rule_list.[N].uuid
    string    规则ID
  category_groups.[N].rule_list.[N].rule_type
    string    规则类型, CUSTOM, BUILTIN
  category_groups.[N].rule_list.[N].secrecy_level
    string    密级
  category_groups.[N].rule_list.[N].secrecy_level_num
    integer    密级层级
  category_groups.[N].rule_list.[N].name
    string    规则名称
  category_groups.[N].rule_list.[N].guid
    string    guid
  category_groups.[N].rule_list.[N].enable
    boolean    规则是否开启
  category_groups.[N].rule_list.[N].method
    string    规则方式, REGULAR, NONE, DEFAULT, COMBINE
  category_groups.[N].rule_list.[N].content_expression
    string    内容表达式
  category_groups.[N].rule_list.[N].column_expression
    string    列表达式
  category_groups.[N].rule_list.[N].commit_expression
    string    备注表达式
  category_groups.[N].rule_list.[N].combine_expression
    string    条件表达式
  category_groups.[N].rule_list.[N].project_id
    string    项目ID
  category_groups.[N].rule_list.[N].description
    string    规则描述
  category_groups.[N].rule_list.[N].created_by
    string    策略创建人
  category_groups.[N].rule_list.[N].created_at
    integer    策略创建时间
  category_groups.[N].rule_list.[N].updated_by
    string    策略更新人
  category_groups.[N].rule_list.[N].updated_at
    integer    策略更新时间
  category_groups.[N].rule_list.[N].builtin_rule_id
    string    内置规则ID
  category_groups.[N].rule_list.[N].category_id
    string    分类ID
  category_groups.[N].rule_list.[N].instance_id
    string    实例ID
  category_groups.[N].rule_list.[N].match_type
    string    匹配类型
  category_groups.[N].root_id
    string    分类树根节点
  category_groups.[N].parent_id
    string    父分类节点
  category_groups.[N].category_path
    string    分类树路径
  category_groups.[N].create_by
    string    创建者
  category_groups.[N].create_time
    integer    创建时间
  category_groups.[N].update_by
    string    更新者
  category_groups.[N].update_time
    integer    更新时间
  category_groups.[N].project_id
    string    项目id
  category_groups.[N].instance_id
    string    实例id
  category_groups.[N].synchronize
    boolean    同步（默认都同步资产）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category_groups": [
    {
      "category_id": "555fb01bfcf04fed8623f6cfe81ef9b8",
      "category_level": 0,
      "category_name": "测试分类名",
      "category_path": "测试分类名",
      "children": [],
      "create_by": "chenxiaoyu",
      "create_time": 1717055180592,
      "description": "this is a example catagory",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "parent_id": "-1,",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "root_id": "555fb01bfcf04fed8623f6cfe81ef9b8",
      "rule_list": null,
      "synchronize": false,
      "update_by": null,
      "update_time": null
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
