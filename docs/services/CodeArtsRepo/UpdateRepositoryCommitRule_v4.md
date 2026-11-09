# UpdateRepositoryCommitRule

修改仓库提交规则

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/commit-rules/{{commit_rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --commit_rule_id
    required    integer    path    **参数解释：**
    仓库提交规则ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-2147483647
    **默认取值：**
    不涉及。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --branch_name
    required    string    body    **参数解释：**
    分支规则。
    **约束限制：**
    必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    规则名称。
    **约束限制：**
    必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --allowed_binary_file_name_regex
    optional    string    body    **参数解释：**
    二进制文件白名单（可直接入库的文件）。
    所有被推送的二进制文件名必须进行正则表达式匹配， 例如: (\.png|\.xls|\.xlsx|\.docx|\.doc)$ 。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --allowed_modify_binary
    optional    boolean    body    **参数解释：**
    允许修改二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，允许修改二进制文件。
    - false，禁止修改二进制文件。
    **默认取值：**
    不涉及。
  --author_email_regex
    optional    string    body    **参数解释：**
    提交人邮箱地址的正则表达式。
    所有提交者邮箱地址都必须进行正则表达式匹配， 例如: @my-company.com$。如果此字段为空，则允许任何提交邮箱地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --author_regex
    optional    string    body    **参数解释：**
    提交人的正则表达式。
    提交人必须进行正则表达式匹配， 例如: /([a-zA-Z]\d){7}/。如果此字段为空，则允许任何提交人。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --binary_gate_enabled
    optional    boolean    body    **参数解释：**
    禁止新增二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止新增二进制文件。
    - false，允许新增二进制文件。
    **默认取值：**
    不涉及。
  --commit_message_negative_regex
    optional    string    body    **参数解释：**
    提交信息负面匹配规则。
    所有提交消息都必须进行正则表达式匹配，例如: \d+\..*。 符合正则匹配，则不允许提交。若此字段为空，则允许任何提交消息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --commit_message_regex
    optional    string    body    **参数解释：**
    提交信息匹配规则。
    所有提交消息都必须进行正则表达式匹配， 例如: \d+\..*。 若符合正则匹配，则允许提交。若此字段为空，则允许任何提交消息。 您也可以设置在提交信息中必须包含工作项单号，实现代码的E2E追溯。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --effective_date
    optional    string    body    **参数解释：**
    规则生效时间， 例如: 2025-8-19。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --max_file_size
    optional    integer    body    **参数解释：**
    单文件大小限制（MB）。
    单文件大小超过上述规格的添加或更新推送将被拒绝，Repo建议的最佳上限值为50MB。 系统支持单文件提交的最大值为300MB。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    50
  --privileged_user_ids.[N]
    optional    array<integer>    body    **参数解释：**
    特权用户ID列表（特权用户可直接推送所有二进制文件入库。
    只有特权用户能推送二进制文件。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --prohibited_file_name_regex
    optional    string    body    **参数解释：**
    禁止提交的文件名称的正则表达式。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --skip_rule_check
    optional    boolean    body    **参数解释：**
    跳过规则检测。
    **约束限制：**
    仅CR仓库支持此参数。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --skip_rule_end_date
    optional    string    body    **参数解释：**
    跳过规则检测失效时间， 例如: 2025-8-19 10:00:00。
    **约束限制：**
    仅CR仓库支持此参数。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allowed_binary_file_name_regex": "string",
    "allowed_modify_binary": true,
    "author_email_regex": "string",
    "author_regex": "string",
    "binary_gate_enabled": true,
    "branch_name": "string",
    "commit_message_negative_regex": "string",
    "commit_message_regex": "string",
    "effective_date": "string",
    "max_file_size": 0,
    "name": "string",
    "privileged_user_ids": [
      {}
    ],
    "prohibited_file_name_regex": "string",
    "skip_rule_check": true,
    "skip_rule_end_date": "string"
  },
  "path": {
    "commit_rule_id": 1,
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    主键ID。
    **取值范围：**
    不涉及。
  repository_id
    integer    **参数解释：**
    仓库ID。
    **取值范围：**
    不涉及。
  commit_message_regex
    string    **参数解释：**
    提交信息匹配规则。
  commit_message_negative_regex
    string    **参数解释：**
    提交信息负面匹配规则。
  prohibited_file_name_regex
    string    **参数解释：**
    禁止提交的文件名称。
  author_email_regex
    string    **参数解释：**
    提交人邮箱地址。
  max_file_size
    integer    **参数解释：**
    单文件大小限制（MB）。
  allowed_max_file_size
    integer    **参数解释：**
    允许的最大单文件大小（MB）。
  effective_date
    string    **参数解释：**
    规则生效时间。
  binary_gate_enabled
    boolean    **参数解释：**
    是否禁止新增二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止新增二进制文件。
    - false，允许新增二进制文件。
  privileged_users.[N].id
    integer    **参数解释：**
     用户id
    **约束限制：**
    不涉及。
  privileged_users.[N].name
    string    **参数解释：**
     用户名称
    **约束限制：**
    不涉及。
  privileged_users.[N].username
    string    **参数解释：**
     用户名
    **约束限制：**
    不涉及。
  privileged_users.[N].state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active，激活。
    - blocked，禁用。
  privileged_users.[N].service_license_status
    integer    **参数解释：**
     服务级权限状态 0：停用 1：启用
    **约束限制：**
    不涉及。
  privileged_users.[N].name_cn
    string    **参数解释：**
     用户中文名称
    **约束限制：**
    不涉及。
  privileged_users.[N].nick_name
    string    **参数解释：**
     用户昵称
    **约束限制：**
    不涉及。
  privileged_users.[N].tenant_name
    string    **参数解释：**
     租户名称
    **约束限制：**
    不涉及。
  allowed_modify_binary
    boolean    **参数解释：**
    是否允许修改二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，允许修改二进制文件。
    - false，禁止修改二进制文件。
  allowed_binary_file_name_regex
    string    **参数解释：**
    二进制文件白名单（可直接入库的文件）。
  author_regex
    string    **参数解释：**
    提交人。
  updated_at
    string    **参数解释：**
    更新时间。
  name
    string    **参数解释：**
    规则名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  branch_name
    string    **参数解释：**
    分支规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  created_at
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  skip_rule_check
    boolean    **参数解释：**
    跳过规则检测。
    **约束限制：**
    仅CR仓库支持此参数。
  skip_rule_end_date
    string    **参数解释：**
    跳过规则检测失效时间， 例如: 2025-8-19。
    **约束限制：**
    仅CR仓库支持此参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allowed_binary_file_name_regex": "test",
  "allowed_max_file_size": 300,
  "allowed_modify_binary": true,
  "author_email_regex": "test",
  "author_regex": "test",
  "binary_gate_enabled": true,
  "branch_name": "2",
  "commit_message_negative_regex": "test",
  "commit_message_regex": "test",
  "created_at": "2025-06-20T17:37:55+08:00",
  "effective_date": "2025-01-14T20:13:56+08:00",
  "id": 169352,
  "max_file_size": 50,
  "name": "2",
  "privileged_users": [
    {
      "id": 9124,
      "name": "test_user",
      "name_cn": "test_user",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "test_tenant",
      "username": "test_user"
    }
  ],
  "prohibited_file_name_regex": "test",
  "repository_id": 2112035798,
  "updated_at": "2025-06-20T17:37:55+08:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
