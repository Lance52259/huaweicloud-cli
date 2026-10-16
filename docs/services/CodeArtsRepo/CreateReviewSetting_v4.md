# CreateReviewSetting

创建/更新检视意见设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/review-settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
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

1. 执行 `hcloud CodeArtsRepo CreateReviewSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateReviewSetting/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateReviewSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "categories_and_modules_enabled": true,
  "note_required_attributes": [
    {
      "is_required": true,
      "name": "AssigneeId"
    },
    {
      "is_required": true,
      "name": "Body"
    },
    {
      "is_required": true,
      "name": "ReviewCategories"
    },
    {
      "is_required": true,
      "name": "ReviewModules"
    },
    {
      "is_required": true,
      "name": "Severity"
    }
  ],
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
