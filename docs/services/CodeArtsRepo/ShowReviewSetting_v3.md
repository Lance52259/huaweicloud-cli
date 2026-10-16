# ShowReviewSetting

获取检视意见设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/review_setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库短id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowReviewSetting/v3 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.categories_and_modules_enabled
    boolean    是否开启检视意见分类和模块
  result.secondary_category_enabled
    boolean    是否开启二级分类
  result.forbidden_add_to_issue
    boolean    是否禁止关联issue
  result.primary_categories.[N].key
    string    key
  result.primary_categories.[N].name_zh
    string    中文名
  result.primary_categories.[N].name_en
    string    英文名
  result.review_default_categories.[N]
    array<string>    默认分类
  result.review_customized_categories.[N]
    array<string>    自定义分类
  result.review_modules.[N]
    array<string>    检视意见模块
  result.source_id
    integer    目标id
  result.source_type
    string    目标类型
  result.source_path
    string    目标路径
  result.secondary_category_type
    string    二级分类类型
  result.secondary_categories.[N].key
    string    key
  result.secondary_categories.[N].name_zh
    string    中文名
  result.secondary_categories.[N].name_en
    string    英文名
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "categories_and_modules_enabled": true,
    "primary_categories": [
      {
        "key": "design",
        "name_en": "Code design",
        "name_zh": "代码设计"
      },
      {
        "key": "regulations",
        "name_en": "Programming guideline",
        "name_zh": "编程军规问题"
      }
    ],
    "review_customized_categories": [
      "xxx",
      "yyy"
    ],
    "review_default_categories": [
      "design",
      "regulations"
    ],
    "review_modules": [
      "aaa",
      "bbb",
      "ccc"
    ],
    "secondary_category_enabled": false,
    "source_id": 2111699786,
    "source_path": "DevOpsqlcylxm00004/project-test",
    "source_type": "Project"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
