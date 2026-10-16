# ListProjectTags

查询标签信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/cfw-cfw/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

```bash
hcloud CFW ListProjectTags --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释**：
    标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  tags.[N].value.[N]
    array<string>    tag值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "test",
      "value": [
        "1"
      ]
    },
    {
      "key": "tag_zjw-1",
      "value": [
        "1"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
