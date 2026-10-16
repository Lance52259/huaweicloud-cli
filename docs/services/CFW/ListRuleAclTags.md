# ListRuleAclTags

查询规则标签

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/cfw-acl/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    必须为数字
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    必须为数字
    **取值范围**：
    大于或等于0
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud CFW ListRuleAclTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListRuleAclTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListRuleAclTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **取值范围**：
    大于或等于0
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.total
    integer    **参数解释**：
    规则标签总数
    **取值范围**：
    大于0
  data.records.[N].tag_id
    string    **参数解释**：
    规则标签ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].tag_key
    string    **参数解释**：
    规则标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].tag_value
    string    **参数解释**：
    规则标签值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 1000,
    "offset": 0,
    "records": [
      {
        "tag_id": "98fdf013-e7ad-4581-9c71-6de04c76a18f",
        "tag_key": "1",
        "tag_value": "1"
      },
      {
        "tag_id": "36e6fbfe-7fcd-48be-872b-4f6074e1e4e8",
        "tag_key": "1",
        "tag_value": "2"
      },
      {
        "tag_id": "0bf41046-6587-42f2-8399-a6864022b504",
        "tag_key": "测试",
        "tag_value": "测试"
      }
    ],
    "total": 3
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
