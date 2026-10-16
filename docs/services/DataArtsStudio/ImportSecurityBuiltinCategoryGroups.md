# ImportSecurityBuiltinCategoryGroups

导入预置分类。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/data-category/import-builtin-category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言
    * zh-cn 中文
    * en-us 英文
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --rule_secrecy_level_list.[N].builtin_rule_id
    optional    string    body    内置规则模板id。
  --rule_secrecy_level_list.[N].secrecy_level
    optional    string    body    密级id，获取方法请参见[获取数据密级](ListSecuritySecrecyLevels.xml)。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule_secrecy_level_list": [
      {
        "builtin_rule_id": "value",
        "secrecy_level": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].import_status
    string    导入状态
    * success 导入成功
    * failed 导入失败
  result.[N].import_error_message
    string    导入错误原因。
  result.[N].rule_result.[N].import_status
    string    导入状态
    * success 导入成功
    * failed 导入失败
  result.[N].rule_result.[N].import_error_message
    string    导入错误原因。
  result.[N].rule_result.[N].uuid
    string    内置规则模板id。
  result.[N].rule_result.[N].import_data_classification_rule.uuid
    string    数据识别规则id。
  result.[N].rule_result.[N].import_data_classification_rule.classification_type
    string    识别规则类型
    * BUILTIN 内置
    * CUSTOM 自定义
  result.[N].rule_result.[N].import_data_classification_rule.secrecy_level
    string    数据密级id。
  result.[N].rule_result.[N].import_data_classification_rule.name
    string    数据识别规则名称。
  result.[N].rule_result.[N].import_data_classification_rule.enable
    boolean    是否启用。
  result.[N].rule_result.[N].import_data_classification_rule.method
    string    识别规则类型
    * NONE 无
    * REGULAR 正则表达式
    * DEFAULT 默认
  result.[N].rule_result.[N].import_data_classification_rule.description
    string    描述。
  result.[N].rule_result.[N].import_data_classification_rule.category_id
    string    数据分类id。
  result.[N].rule_result.[N].import_data_classification_rule.builtin_rule_id
    string    预置规则id。
  result.[N].rule_result.[N].import_data_classification_rule.updated_by
    string    更新人。
  result.[N].rule_result.[N].import_data_classification_rule.update_at
    integer    更新时间。
  result.[N].rule_result.[N].import_data_classification_rule.created_by
    string    创建人。
  result.[N].rule_result.[N].import_data_classification_rule.create_at
    integer    创建时间。
  result.[N].rule_result.[N].rule_name
    string    数据识别规则名称。
  result.[N].rule_result.[N].rule_type
    string    数据识别规则类型
    * REGEX 正则表达式
    * KEYWORD 关键字
  result.[N].rule_result.[N].rule_desc
    string    规则描述。
  result.[N].rule_result.[N].rule_name_en
    string    英文名称。
  result.[N].rule_result.[N].rule_desc_en
    string    英文描述。
  result.[N].rule_result.[N].country
    string    规则所属地区。
  result.[N].uuid
    string    数据分类id。
  result.[N].name
    string    数据分类名称。
  result.[N].description
    string    数据分类描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "children": [],
      "description": null,
      "import_error_message": null,
      "import_status": "success",
      "name": "个人信息",
      "rule_result": [
        {
          "country": "China",
          "import_data_classification_rule": {
            "builtin_rule_id": "a5adcb7a81f011e9a870765a9db3b202",
            "category_id": "d4e8d3a67f984bc49907046e8fe37db0",
            "classification_type": "BUILTIN",
            "create_at": 1716773669838,
            "created_by": "user1",
            "description": "中国身份证号",
            "enable": true,
            "method": "DEFAULT",
            "name": "中国身份证号",
            "secrecy_level": "8a9481b68f7a96e7018fb7ae6814021b",
            "update_at": 1716773669838,
            "updated_by": "user1",
            "uuid": "8a9481b68f7a96e7018fb7af4bce0221"
          },
          "import_error_message": null,
          "import_status": "success",
          "rule_desc": "中国身份证号",
          "rule_desc_en": "ID card number in (China)",
          "rule_name": "中国身份证号",
          "rule_name_en": "ID_Card_Number_(China)",
          "rule_type": "REGEX",
          "uuid": "a5adcb7a81f011e9a870765a9db3b202"
        }
      ],
      "uuid": "17fc7b0053c246518ade09feca480000"
    }
  ]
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
