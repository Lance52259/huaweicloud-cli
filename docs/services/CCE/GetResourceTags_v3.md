# GetResourceTags

该API用于查询资源标签

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /cce/v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**：
    资源id。例：集群id，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --resource_type
    required    string    path    **参数解释**：
    资源类型
    **约束限制：**
    不涉及
    **取值范围：**
    - cce-cluster：集群
    
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE GetResourceTags/v3 --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  tags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  sys_tags.[N].key
    string    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  sys_tags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "key2",
      "value": "value2"
    }
  ],
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
