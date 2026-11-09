# ListCriterionSetsByLanguage

该API用于查询项目下某一语言的规则集列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v1/criterionsets/language`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --language
    required    string    query    **参数解释:**
    规则集语言。
    **约束限制:**
    不涉及。
    **取值范围:**
    当前支持的语言有：
    - ARKTS
    - C#
    - CANGJIE
    - C++
    - CSS
    - GO
    - HTML
    - JAVA
    - JAVASCRIPT
    - KOTLIN
    - LUA
    - PHP
    - PYTHON
    - RUST
    - SCALA
    - SHELL
    - SQL
    - TERRAFORM
    - TYPESCRIPT
    - AZURERESOURCEMANAGER
    - DOCKER
    - KUBERNETES
    **默认取值：**
    不涉及。
  --project_id
    required    string    query    **参数解释:**
    项目的32位UUID，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk)[查询项目列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口获取。
    **约束限制:**
    不涉及。
    **取值范围:**
    32位UUID。
    **默认取值:**
    不涉及。
  --is_reliable
    optional    string    query    是否可信
  --page
    optional    integer    query    **参数解释:**
    规则集页数。
    **约束限制:**
    不涉及。
    **取值范围:**
    0-999
    **默认取值:**
    1
  --page_size
    optional    integer    query    **参数解释:**
    每页规则集数量。
    **约束限制:**
    不涉及。
    **取值范围:**
    1~1000
    **默认取值:**
    1000
  --search
    optional    string    query    **参数解释:**
    搜索关键字。
    **约束限制:**
    不涉及。
    **取值范围:**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck ListCriterionSetsByLanguage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ListCriterionSetsByLanguage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "is_reliable": "value",
    "language": "value",
    "page": 1,
    "page_size": 1,
    "project_id": "value",
    "search": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck ListCriterionSetsByLanguage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "httpStatus": "OK",
  "result": {
    "criterionSetList": [
      {
        "canDelete": false,
        "canEdit": false,
        "childSets": [],
        "comments": "",
        "createTime": "2020-11-13 15:36:01.0",
        "creator": "SYSTEM",
        "creatorId": "",
        "deptId": "",
        "deptName": "",
        "folder": "三层运营规则集/JAVA语言原生工具规则集/",
        "id": "8dd7fcc36f4b497f874984644deea64a",
        "isProjectDefault": "0",
        "isRecommand": "0",
        "isReliable": true,
        "isSystemDefault": "0",
        "isSystemSet": "0",
        "language": "JAVA",
        "lastReviser": "SYSTEM",
        "lastUpdateTime": "2020-11-13 15:36:01",
        "managers": "",
        "name": "Checkstyle",
        "numCriterion": 0,
        "order": 37,
        "parentFolderId": "891db33c55e944b7b418bb2423af5491",
        "parentId": "891db33c55e944b7b418bb2423af5491",
        "parentSetNames": "",
        "recommandType": "0",
        "reliableTag": "",
        "type": "tool"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.xxxxxxxx.400",
  "error_msg": "请求参数校验失败,请检查请求参数是否正确。"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
