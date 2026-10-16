# ListProgramFields

查询项目空间的IR或者RR字段

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --field_type
    required    string    query    查询类型：可选RR | IR
```

## 请求示例

```bash
hcloud ProjectMan ListProgramFields --cli-profile=profileName --program_id=value --field_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fields.[N].id
    string    字段id
  fields.[N].label
    string    字段在页面上显示的含义
  fields.[N].options.[N].id
    string    该字段可填入的值，创建RR时填入
  fields.[N].options.[N].name
    string    字段名称
  fields.[N].options.[N].label
    string    该字段值在页面显示的值
  fields.[N].type
    string    字段的类型
  fields.[N].option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  fields.[N].name
    string    字段名称
  fields.[N].required_can_update
    boolean    更新是否必填
  fields.[N].default_value_can_update
    boolean    字段的默认值是否可以更改
  fields.[N].config.field_id
    string    字段id
  fields.[N].config.required
    boolean    是否必填
  fields.[N].config.default_value.[N].id
    string    默认值id
  fields.[N].config.default_value.[N].label
    string    字段值页面显示含义
  fields.[N].config.default_value.[N].name
    string    字段值名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fields": [
    {
      "config": {
        "default_value": [
          {
            "id": "builtin#importance_minor",
            "label": "一般",
            "name": "一般"
          }
        ],
        "field_id": "10",
        "required": true
      },
      "default_value_can_update": true,
      "id": "1",
      "label": "标题",
      "name": "Subject",
      "option_source": "User",
      "options": [
        {
          "id": "builtin#priority_low",
          "label": "低",
          "name": "优先级"
        }
      ],
      "required_can_update": true,
      "type": "Select"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
