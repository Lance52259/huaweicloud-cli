# CreateTask

新建检查任务但是不执行。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --git_branch
    required    string    body    **参数解释：**
    计划创建任务的对应代码仓的分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --git_url
    required    string    body    **参数解释：**
    代码仓地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    repo仓传以git开头的地址；非repo仓传以http开头的地址。
    **默认取值：**
    不涉及。
  --access_token
    optional    string    body    **参数解释：**
    密码或访问密钥/令牌，username，用于在创建三方仓时，由Check服务创建1个通用git扩展点，从而保存代码仓信息。
    **约束限制：**
    username、access_token组合与endpoint_id 2选1使用。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --check_type.[N]
    optional    array<string>    body    **参数解释：**
    废弃参数
  --enable_fossbot
    optional    boolean    body    **参数解释：**
    废弃参数
  --endpoint_id
    optional    string    body    **参数解释：**
    用户预先创建的项目下的代码源扩展点ID，保存了代码仓信息。创建第三方代码源任务，若未填写endpoint，会自动创建扩展点，需要账号有创建扩展点权限，且项目下扩展点未达到上限。
    **约束限制：**
    username、access_token组合与endpoint_id 2选1使用。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --inc_config.action
    optional    string    body    **参数解释：**
    创建MR增量任务时需传。
    **约束限制：**
    不涉及。
    **取值范围：**
    open。
    **默认取值：**
    不涉及。
  --inc_config.event_type
    optional    string    body    **参数解释：**
    创建MR增量任务时需传。
    **约束限制：**
    不涉及。
    **取值范围：**
    merge_request。
    **默认取值：**
    不涉及。
  --inc_config.git_source_branch
    optional    string    body    **参数解释：**
    MR增量任务的源分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --inc_config.git_target_branch
    optional    string    body    **参数解释：**
    MR增量任务的目标分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --inc_config.merge_id
    optional    string    body    **参数解释：**
    MR编号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --inc_config.parent_task_id
    optional    string    body    **参数解释：**
    需要关联的任务ID。
    **约束限制：**
    32位UUID。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --inc_config.title
    optional    string    body    **参数解释：**
    创建MR增量任务时需传，MR标题。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --language.[N]
    optional    array<string>    body    **参数解释：**
    启用的检查语言，数组格式，支持的语言请关注服务更新特性文档。
    **约束限制：**
    与rule_sets 2选1使用。
  --resource_pool_id
    optional    string    body    **参数解释：**
    用户购买的资源池ID，创建任务时如传此参数，任务将使用对应资源池进行检查。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --rule_sets.[N].language
    optional    string    body    **参数解释：**
    检查语言，支持的语言请关注服务更新特性文档。
    **约束限制:**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --rule_sets.[N].ruleset_id
    optional    string    body    **参数解释：**
    规则集ID。
    **约束限制:**
    长度为[1~32]个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sm_level
    optional    string    body    **参数解释：**
    [密级ID,可见信息密级的ID，从页面接口GET https://{endpoint}/projects/v1/options的响应参数中获取，其中的code值即为密级ID。](tag:hcs_sm,hcs_sitesm)[该参数暂无业务意义，传0即可。](tag:fcs)
    **约束限制：**
    [租户开启密级功能后必传。](tag:hcs_sm,hcs_sitesm)[不涉及。](tag:fcs)
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --task_type
    optional    string    body    **参数解释：**
    任务类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - full：代码仓分支对应的全量任务。
    - inc：MR增量任务。
    **默认取值：**
    full
  --username
    optional    string    body    **参数解释：**
    用户名，与access_token联合使用，用于在创建三方仓时，由Check服务创建1个通用git扩展点，从而保存代码仓信息。
    **约束限制：**
    username、access_token组合与endpoint_id 2选1使用。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CreateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_token": "testxxxxtest",
    "check_type": [
      {}
    ],
    "enable_fossbot": true,
    "endpoint_id": "cd9f6b87ffae43f08cc70a24c7fd7482",
    "git_branch": "master",
    "git_url": "https://github.*******.git",
    "inc_config": {
      "action": "open",
      "event_type": "merge_request",
      "git_source_branch": "develop",
      "git_target_branch": "master",
      "merge_id": "12321",
      "parent_task_id": "4d8b52e071ce4f73bb552d27076f5e1a",
      "title": "新增测试用例"
    },
    "language": [
      {}
    ],
    "resource_pool_id": "cd9f6b87ffae43f08cc70a24c7fd7482",
    "rule_sets": [
      {
        "language": "CPP",
        "ruleset_id": "4d8b52e071ce4f73bb552d27076f5e1a"
      }
    ],
    "sm_level": "value",
    "task_type": "full",
    "username": "test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "d161fd0**********cb3c1d6a783e"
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
