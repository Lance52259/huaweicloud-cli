# ShowReviewSetting

获取检视意见设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/review-setting`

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
  --take_effect
    optional    boolean    query    **参数解释：**
    设置是否继承上层配置。
    **取值范围：**
    - true, 返回从上层继承配置。
    - false, 只返回自身配置。
  --with_default_review_categories
    optional    boolean    query    **参数解释：**
    额外返回可勾选检视意见分类和系统预置检视意见分类。
    **取值范围：**
    - true, 返回可勾选检视意见分类和系统预置检视意见分类。
    - false, 不返回可勾选检视意见分类和系统预置检视意见分类。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowReviewSetting/v4 --cli-profile=profileName --repository_id=1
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
