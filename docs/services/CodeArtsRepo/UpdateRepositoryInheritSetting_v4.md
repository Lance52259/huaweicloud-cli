# UpdateRepositoryInheritSetting

修改仓库继承设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/inherit-setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.[N].inherit_mod
    optional    string    body    **参数解释：**
    继承设置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - inherit，继承上级配置。
    - custom，使用当前仓库配置。
    **默认取值：**
    不涉及。
  --data.[N].name
    optional    string    body    **参数解释：**
    设置源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - protected_branches，保护分支设置。
    - protected_tags，保护Tag设置。
    - repository_settings，仓库设置。
    - push_rules，提交规则设置。
    - merge_requests，合并请求设置。
    - mr_branch_policies，分支策略设置。
    - reviews，检视意见设置。
    - e2e_settings，E2E设置。
    - watermark，水印设置。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo UpdateRepositoryInheritSetting/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    **参数解释：**
    设置源类型。
    **取值范围：**
    - protected_branches，保护分支设置。
    - protected_tags，保护Tag设置。
    - repository_settings，仓库设置。
    - push_rules，提交规则设置。
    - merge_requests，合并请求设置。
    - mr_branch_policies，分支策略设置。
    - reviews，检视意见设置。
    - e2e_settings，E2E设置。
    - watermark，水印设置。
  [N].inherit_mod
    string    **参数解释：**
    继承设置。
    **取值范围：**
    - inherit，继承上级配置。
    - custom，使用当前仓库配置。
    - force_inherit，强制继承上级配置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "inherit_mod": "inherit",
    "name": "protected_branches"
  },
  {
    "inherit_mod": "custom",
    "name": "protected_tags"
  },
  {
    "inherit_mod": "inherit",
    "name": "repository_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "push_rules"
  },
  {
    "inherit_mod": "inherit",
    "name": "merge_requests"
  },
  {
    "inherit_mod": "inherit",
    "name": "mr_branch_policies"
  },
  {
    "inherit_mod": "inherit",
    "name": "reviews"
  },
  {
    "inherit_mod": "inherit",
    "name": "e2e_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "watermark"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
