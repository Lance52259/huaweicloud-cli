# CreateConfigurationDictionaries

创建字典数据

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/configurations/dictionaries`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    用户当前语言环境
  --dict_list.[N].description
    optional    string    body    字典描述信息
  --dict_list.[N].dict_code
    optional    string    body    字典code码
  --dict_list.[N].dict_id
    optional    string    body    字典id
  --dict_list.[N].dict_key
    optional    string    body    字典key
  --dict_list.[N].dict_pcode
    optional    string    body    字典关联的父code
  --dict_list.[N].dict_pkey
    optional    string    body    字典key
  --dict_list.[N].dict_val
    optional    string    body    字典值
  --dict_list.[N].extend_field
    optional    object    body    额外字段
  --dict_list.[N].language
    optional    string    body    用户当前语言环境
  --dict_list.[N].scope
    optional    string    body    字典所属领域
  --dict_list.[N].version
    optional    string    body    版本号
  --is_built_in
    optional    boolean    body    是否创建内置字典
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateConfigurationDictionaries/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateConfigurationDictionaries/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dict_list": [
      {
        "description": "Alert comment action",
        "dict_code": "Open",
        "dict_id": "1",
        "dict_key": "alert_comments",
        "dict_pcode": "string",
        "dict_pkey": "alert_comments",
        "dict_val": "Open",
        "extend_field": "",
        "language": "zh",
        "scope": "ALERT",
        "version": "1.0.0"
      }
    ],
    "is_built_in": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateConfigurationDictionaries/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_list.[N].id
    string    uuid
  success_list.[N].version
    string    版本号
  success_list.[N].dict_id
    string    字典id
  success_list.[N].dict_key
    string    字典key
  success_list.[N].dict_code
    string    字典code
  success_list.[N].dict_val
    string    字典值
  success_list.[N].dict_pkey
    string    字典关联的父key
  success_list.[N].dict_pcode
    string    字典关联的父code
  success_list.[N].create_time
    string    创建时间
  success_list.[N].update_time
    string    更新时间
  success_list.[N].publish_time
    string    发布时间
  success_list.[N].scope
    string    字典所属领域
  success_list.[N].description
    string    字典描述信息
  success_list.[N].extension_field
    object    额外字段
  success_list.[N].project_id
    string    **参数解释：**
    项目ID，用于明确项目归属，配置后可通过该ID查询项目下资产，可以通过调用API获取，也可以从控制台获取。[获取项目ID](secmaster_03_0014.xml)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  success_list.[N].language
    string    用户当前语言环境
  failed_list.[N].id
    string    uuid
  failed_list.[N].version
    string    版本号
  failed_list.[N].dict_id
    string    字典id
  failed_list.[N].dict_key
    string    字典key
  failed_list.[N].dict_code
    string    字典code
  failed_list.[N].dict_val
    string    字典值
  failed_list.[N].dict_pkey
    string    字典关联的父key
  failed_list.[N].dict_pcode
    string    字典关联的父code
  failed_list.[N].create_time
    string    创建时间
  failed_list.[N].update_time
    string    更新时间
  failed_list.[N].publish_time
    string    发布时间
  failed_list.[N].scope
    string    字典所属领域
  failed_list.[N].description
    string    字典描述信息
  failed_list.[N].extension_field
    object    额外字段
  failed_list.[N].project_id
    string    **参数解释：**
    项目ID，用于明确项目归属，配置后可通过该ID查询项目下资产，可以通过调用API获取，也可以从控制台获取。[获取项目ID](secmaster_03_0014.xml)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  failed_list.[N].language
    string    用户当前语言环境
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_list": [
    {
      "create_time": "2024-04-26T16:08:09Z+0800",
      "description": "Alert",
      "dict_code": "Open",
      "dict_id": 1,
      "dict_key": "alert_comments",
      "dict_pcode": "Open",
      "dict_pkey": "alert_comments",
      "dict_val": "Open",
      "id": "02421dc8-6c80-48ed-a705-0f149f8abb77",
      "language": "zh",
      "project_id": "15645*****************341da6",
      "publish_time": "2024-04-26T16:08:09Z+0800",
      "scope": "ALERT",
      "update_time": "2024-04-26T16:08:09Z+0800",
      "version": "1.0.0"
    }
  ],
  "success_list": [
    {
      "create_time": "2024-04-26T16:08:09Z+0800",
      "description": "Alert",
      "dict_code": "Open",
      "dict_id": 1,
      "dict_key": "alert_comments",
      "dict_pcode": "Open",
      "dict_pkey": "alert_comments",
      "dict_val": "Open",
      "id": "02421dc8-6c80-48ed-a705-0f149f8abb77",
      "language": "zh",
      "project_id": "15645*****************341da6",
      "publish_time": "2024-04-26T16:08:09Z+0800",
      "scope": "ALERT",
      "update_time": "2024-04-26T16:08:09Z+0800",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
