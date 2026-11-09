# BatchValidateUserGroupPermissions

获取当前用户指定的代码组列表中的权限

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/user/groups/group-permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].group_id
    optional    string    body    **参数解释：**
    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
  --[N].group_name
    optional    string    body    **参数解释：**
    代码组名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --[N].project_id
    optional    string    body    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **取值范围：**
    字符串长度32。
```

## 请求示例

```bash
hcloud CodeArtsRepo BatchValidateUserGroupPermissions/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].can_create_group
    boolean    **参数解释：**
    是否可以创建代码组。
  [N].can_craete_project
    boolean    **参数解释：**
    是否可以创建仓库。
  [N].can_set_group
    boolean    **参数解释：**
    是否可以设置代码组。
  [N].group_id
    integer    **参数解释：**
    代码组id。
  [N].group_visibility
    string    **参数解释：**
    可见性, private public。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "can_craete_project": true,
    "can_create_group": true,
    "can_set_group": true,
    "group_id": 2111927182,
    "group_visibility": "private"
  }
]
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
