# UpdateProjectReviewSettings

创建/更新项目检视意见设置(不含必填项)

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/review-settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --categories_and_modules_enabled
    optional    boolean    body    **参数解释：**
    是否启用启用检视意见分类与模块。
  --is_assignee_id_required
    optional    boolean    body    **参数解释：**
    是否勾选指派给。
  --is_review_categories_required
    optional    boolean    body    **参数解释：**
    是否勾选意见分类。
  --is_review_modules_required
    optional    boolean    body    **参数解释：**
    是否勾选意见模块。
  --review_customized_categories.[N]
    optional    array<string>    body    **参数解释：**
    自定义分类列表。
  --review_default_categories.[N]
    optional    array<string>    body    **参数解释：**
    检视意见分类(已勾选的分类的key列表)。
  --review_modules.[N]
    optional    array<string>    body    **参数解释：**
    检视意见模块。
  --secondary_category_enabled
    optional    boolean    body    **参数解释：**
    是否启用系统预置检视意见分类。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateProjectReviewSettings/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateProjectReviewSettings/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "categories_and_modules_enabled": true,
    "is_assignee_id_required": true,
    "is_review_categories_required": true,
    "is_review_modules_required": true,
    "review_customized_categories": [
      {}
    ],
    "review_default_categories": [
      {}
    ],
    "review_modules": [
      {}
    ],
    "secondary_category_enabled": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateProjectReviewSettings/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  categories_and_modules_enabled
    boolean    **参数解释：**
    是否启用启用检视意见分类与模块。
  secondary_category_enabled
    boolean    **参数解释：**
    是否启用系统预置检视意见分类。
  primary_categories.[N].key
    string    **参数解释：**
    检视意见分类key。
  primary_categories.[N].name_zh
    string    **参数解释：**
    检视意见分类中文名。
  primary_categories.[N].name_en
    string    **参数解释：**
    检视意见分类英文名。
  review_default_categories.[N]
    array<string>    **参数解释：**
    检视意见分类的key(已勾选)。
  review_customized_categories.[N]
    array<string>    **参数解释：**
    自定义分类。
  review_modules.[N]
    array<string>    **参数解释：**
    检视意见模块。
  secondary_category_type
    string    **参数解释：**
    系统预置检视意见分类类型(启用系统预置检视意见分类时返回，默认'HiCode')。
  secondary_categories.[N].key
    string    **参数解释：**
    检视意见分类key。
  secondary_categories.[N].name_zh
    string    **参数解释：**
    检视意见分类中文名。
  secondary_categories.[N].name_en
    string    **参数解释：**
    检视意见分类英文名。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "categories_and_modules_enabled": true,
  "primary_categories": [
    {
      "key": "realize",
      "name_en": "Algorithm",
      "name_zh": "算法实现"
    },
    {
      "key": "design",
      "name_en": "Code design",
      "name_zh": "代码设计"
    }
  ],
  "review_customized_categories": [
    "分类"
  ],
  "review_default_categories": [
    "realize",
    "design"
  ],
  "review_modules": [
    "模块"
  ],
  "secondary_category_enabled": false
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
