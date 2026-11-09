# ListGroupAddableUserGroups

获取代码组下可添加的成员组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/user-groups/addable-list`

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
  --project_id
    required    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **取值范围：**
    字符串长度32。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListGroupAddableUserGroups/v4 --cli-profile=profileName --group_id=1 --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].id
    integer    **参数解释：**
    唯一标识id。
  [N].name
    string    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].user_group_id
    string    **参数解释：**
    成员组id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].tenant_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].group_type
    string    **参数解释：**
    代码组类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].member_count
    integer    **参数解释：**
    成员数量。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "created_at": "2025-06-17T01:45:28.904+08:00",
    "group_type": "normal",
    "id": 291,
    "name": 3123,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-06-17T01:45:28.904+08:00",
    "user_group_id": "a89f298bfcfa42a2804920cba6f6e5c2"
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
