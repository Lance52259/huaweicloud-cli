# ListFileUpperTreeEntries

获取当前文件上级树结构

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/upper-files-tree`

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
  --file_path
    optional    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --ref_name
    optional    string    query    **参数解释：**
    分支或者tag名称。
    **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
    **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    仓库默认分支。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListFileUpperTreeEntries/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    提交ID。
    **取值范围：**
    不涉及。
  [N].name
    string    **参数解释：**
    文件名称。
    **取值范围：**
    不涉及。
  [N].type
    string    **参数解释：**
    文件结构。
    **取值范围：**
    - commit, 子模块。
    - tree, 目录。
    - blob, 文件
  [N].path
    string    **参数解释：**
    文件路径。
    **取值范围：**
    不涉及
  [N].level
    integer    **参数解释：**
    当前所在目录层级。
    **取值范围：**
    不涉及
  [N].isShownDropDown
    boolean    **参数解释：**
    是否下拉。
    **取值范围：**
    - false, 不下拉。
    - true, 下拉
  [N].folder
    boolean    **参数解释：**
    是否折叠。
    **取值范围：**
    - false, 不折叠。
    - true, 折叠。
  [N].submodule_link
    string    **参数解释：**
    子模块连接。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "children": null,
    "folder": false,
    "id": "39f26b16fdff0242abc4ac3022cb0f1f88c6a523",
    "isShownDropDown": false,
    "level": -1,
    "name": "123",
    "path": "123",
    "submodule_link": null,
    "type": "tree"
  },
  {
    "children": null,
    "folder": false,
    "id": "624c18a4353c2789ada229459ae1aa2f47f3d2dc",
    "isShownDropDown": false,
    "level": -1,
    "name": "1234",
    "path": "1234",
    "submodule_link": null,
    "type": "tree"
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
