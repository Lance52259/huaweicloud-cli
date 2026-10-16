# ListGroupMembers

获取代码组下可添加的成员列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/members/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --access_level
    optional    integer    query    **参数解释：**
    过滤成员的access level， 10待审核 20浏览者 30开发者 40管理员 50所有者
  --join_way
    optional    string    query    **参数解释：**
    成员加入方式 domain 租户 normal 普通 inherit 继承
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --query
    optional    string    query    **参数解释：**
    成员搜索字符串
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "access_level": 1,
    "join_way": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "query": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "access_level": 40,
    "can_remove": true,
    "cn_role_name": "项目经理",
    "current_group_member": true,
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "domain_name": "devcloud_codehub_l00314597_01",
    "group_name": "p_group3",
    "iam_id": "03e2dc950c7441df8d26972e33cadb15",
    "id": 1067730,
    "is_group_creator": false,
    "is_project_admin": false,
    "nick_name": null,
    "path": null,
    "req_role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "req_role_name": "项目经理",
    "role_chinese_name": null,
    "role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "role_name": "项目经理",
    "service_license_status": 1,
    "source_id": 2111919928,
    "user_from": "项目成员",
    "user_group_id": null,
    "user_id": 9091,
    "user_name": "03e2dc950c7441df8d26972e33cadb15"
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
