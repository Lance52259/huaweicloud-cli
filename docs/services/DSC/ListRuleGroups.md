# ListRuleGroups

根据指定的项目ID查询扫描规则组列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/server/scan/groups`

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
hcloud DSC ListRuleGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    规则组总数
  groups.[N].category
    string    规则类别，内置规则(BUILT_IN)或自建规则(BUILT_SELF)
  groups.[N].delete_allowed
    boolean    是否允许删除
  groups.[N].group_desc
    string    规则组描述
  groups.[N].group_name
    string    规则组名称
  groups.[N].id
    string    规则组ID
  groups.[N].rule_names
    string    规则名称
  groups.[N].task_names
    string    扫描任务名称
  groups.[N].is_default
    boolean    是否为默认规则组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "category": "private",
      "group_desc": "xxxx",
      "group_name": "xxxx",
      "id": "xxxxxxxxxxxx",
      "is_default": false,
      "rule_names": "xxxx"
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
