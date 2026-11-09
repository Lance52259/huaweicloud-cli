# ListGroups

获取代码组列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --all_available
    optional    boolean    query    **参数解释：**
    所有可用的代码组。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段，name 名称 path 路径 id 唯一标识 created_at 创建时间 updated_at 更新时间
  --owned
    optional    boolean    query    **参数解释：**
  --search
    optional    string    query    **参数解释：**
    检索内容
  --sort
    optional    string    query    **参数解释：**
    排序顺序 asc顺序 desc逆序
  --starred
    optional    boolean    query    **参数解释：**
    是否关注。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListGroups/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroups/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "all_available": true,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "owned": true,
    "search": "value",
    "sort": "value",
    "starred": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_name
    string    **参数解释：**
    项目名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].ancestor_ids.[N]
    array<integer>    **参数解释：**
    代码组id。
  [N].ancestor_names.[N]
    array<string>    **参数解释：**
    代码组名称。
  [N].develop_mode
    string    **参数解释：**
    开发模式，normal，cr。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].id
    integer    **参数解释：**
    记录id。
  [N].name
    string    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].path
    string    **参数解释：**
    路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].group_level
    integer    **参数解释：**
    代码组层级。
  [N].description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].subgroup_count
    integer    **参数解释：**
    子代码组数量。
  [N].project_count
    integer    **参数解释：**
    仓库数量。
  [N].group_role
    integer    **参数解释：**
    代码组角色。
  [N].group_members_count
    integer    **参数解释：**
    代码组成员数量。
  [N].descendant_type
    string    **参数解释：**
    类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].visibility_level
    integer    **参数解释：**
    可见性 0 20。
  [N].visibility
    string    **参数解释：**
    可见性 private public。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].is_project_admin
    integer    **参数解释：**
    是否为项目创建者。
  [N].is_group_creator
    integer    **参数解释：**
    是否为代码组创建者。
  [N].is_repo_creator
    integer    **参数解释：**
    是否为仓库创建者。
  [N].lfs_enabled
    boolean    **参数解释：**
    lfs是否开启。
  [N].full_name
    string    **参数解释：**
    全名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].full_path
    string    **参数解释：**
    全路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].item_type
    string    **参数解释：**
    item类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].parent_id
    integer    **参数解释：**
    父代码组id。
  [N].my_role.id
    integer    **参数解释：**
    记录id。
  [N].my_role.access_level
    integer    **参数解释：**
    角色。
  [N].my_role.role_namecn
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].my_role.role_namen
    string    **参数解释：**
    角色英文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].my_role.source_id
    integer    **参数解释：**
    资源id。
  [N].my_role.source_type
    string    **参数解释：**
    资源类型。
    **取值范围：Group Project**
    字符串长度不少于1，不超过1000。
  [N].my_role.user_id
    integer    **参数解释：**
    用户id。
  [N].my_role.notification_level
    integer    **参数解释：**
    通知。
  [N].my_role.created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].my_role.updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].my_role.is_project_admin
    integer    **参数解释：**
    是否是项目创建者。
  [N].my_role.is_group_creator
    integer    **参数解释：**
    是否是代码组创建者。
  [N].my_role.is_repo_creator
    integer    **参数解释：**
    是否是仓库创建者。
  [N].my_role.role_show_flag
    integer    **参数解释：**
    角色展示。
  [N].members
    integer    **参数解释：**
    成员。
  [N].web_url
    string    **参数解释：**
    url地址。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].sub_group_count
    integer    **参数解释：**
    子代码组数量。
  [N].last_owner
    boolean    **参数解释：**
    是否为最后所有者。
  [N].starred
    boolean    **参数解释：**
    是否关注。
  [N].roles.[N].role_id
    string    **参数解释：**
    角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].roles.[N].role_name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].roles.[N].role_chinese_name
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "ancestor_ids": [
      2111921555
    ],
    "ancestor_names": [
      "te"
    ],
    "created_at": "2025-06-20T22:32:56+08:00",
    "description": null,
    "develop_mode": "normal",
    "full_name": "te",
    "full_path": "te",
    "id": 2111921555,
    "item_type": "Group",
    "last_owner": true,
    "lfs_enabled": true,
    "members": 2,
    "my_role": {
      "access_level": 50,
      "created_at": "2025-06-20T22:32:56+08:00",
      "id": 1084102,
      "is_group_creator": 1,
      "is_project_admin": 1,
      "is_repo_creator": 0,
      "notification_level": 3,
      "role_namecn": "项目管理员",
      "role_namen": "project_admin",
      "role_show_flag": 6,
      "source_id": 2111921555,
      "source_type": "Namespace",
      "updated_at": "2025-06-20T22:32:56+08:00",
      "user_id": 7574
    },
    "name": "te",
    "parent_id": 2111919908,
    "path": "te",
    "project_count": 0,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "project_name": "Scrum_ltest_sync",
    "roles": [
      {
        "role_chinese_name": "项目经理",
        "role_id": "0216124c276042859cc6124e468a0438",
        "role_name": "Project manager"
      }
    ],
    "starred": false,
    "sub_group_count": 0,
    "visibility": "public",
    "web_url": null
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
