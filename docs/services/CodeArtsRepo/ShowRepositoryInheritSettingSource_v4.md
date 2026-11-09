# ShowRepositoryInheritSettingSource

查看仓库继承设置源

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/inherit-setting-source`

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
  --name
    required    string    query    **参数解释：**
    设置名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    - protected_branches：保护分支。
    - protected_tags：保护Tag。
    - merge_requests：合并请求。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryInheritSettingSource/v4 --cli-profile=profileName --repository_id=1 --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_type
    string    **参数解释：**
    设置源类型。
    **取值范围：**
    - project，项目。
    - group，代码组。
    - repository，仓库。
  source_id
    string    **参数解释：**
    设置源ID。
    **取值范围：**
    1-2147483647
  upward_inherit_editable
    boolean    **参数解释：**
    继承设置是否可修改。
    **取值范围：**
    - true，可修改。
    - false，不可修改。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "source_id": "2112024386",
  "source_type": "repository",
  "upward_inherit_editable": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
