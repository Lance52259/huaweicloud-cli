# ShowTasksRulesets

查询任务的已选规则集列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/tasks/{{task_id}}/rulesets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --limit
    optional    integer    query    每页显示的数量,每页最多显示1000条
  --offset
    optional    integer    query    分页索引，偏移量
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTasksRulesets --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    array    **参数解释：**
    规则集信息。
  data.language
    string    **参数解释：**
    规则集语言。
    **取值范围:**
    自定义语言或者系统内置语言，当前支持的系统内置语言有：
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
  data.status
    string    **参数解释：**
    规则集属性。
    **取值范围:**
    - 0：用户自定义规则集。
    - 1：系统规则集。
  data.template_id
    string    **参数解释：**
    规则集ID。
    **取值范围:**
    长度为[1~32]个字符。
  data.template_name
    string    **参数解释：**
    规则集名称。
    **取值范围:**
    任意中英文，数字，点，连字符-及下划线_。长度为[1~128]个字符。
  data.type
    string    **参数解释：**
    规则集选取状态。
    **取值范围:**
    - selected：已选。
    - optional：可选，指未开启的语言在当前项目下的默认规则集。
  total
    integer    **参数解释：**
    总数。
    **取值范围:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "language": "JAVA",
      "status": "1",
      "template_id": "99f573075fe24e769ad96c676511c823",
      "template_name": "自定义规则集",
      "type": "selected"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
