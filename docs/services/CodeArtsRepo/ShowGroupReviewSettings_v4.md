# ShowGroupReviewSettings

获取代码组检视意见设置(不含必填项)

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/review-settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroupReviewSettings/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
