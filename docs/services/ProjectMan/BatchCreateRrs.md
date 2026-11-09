# BatchCreateRrs

批量创建RR

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/programs/{{program_id}}/rrs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id（提出空间），32位的uuid
  --rrs.[N].dst_program.program_id
    optional    string    body    项目空间id
  --rrs.[N].fields.[N].field_id
    optional    string    body    字段id
  --rrs.[N].fields.[N].name
    optional    string    body    字段名称
  --rrs.[N].fields.[N].value.[N]
    optional    array<string>    body    字段值
  --rrs.[N].parent
    optional    string    body    父RR的id
  --rrs.[N].src_program.program_id
    optional    string    body    项目空间id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan BatchCreateRrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchCreateRrs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rrs": [
      {
        "dst_program": {
          "program_id": "69a509e07c31497daf0b3b7e2c53e52c"
        },
        "fields": [
          {
            "field_id": "1",
            "name": "subject",
            "value": [
              {}
            ]
          }
        ],
        "parent": "4659741708662824065",
        "src_program": {
          "program_id": "69a509e07c31497daf0b3b7e2c53e52c"
        }
      }
    ]
  },
  "path": {
    "program_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan BatchCreateRrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rrs.[N].id
    string    id
  rrs.[N].src_program.program_id
    string    项目空间的id
  rrs.[N].src_program.name
    string    项目空间名称
  rrs.[N].dst_program.program_id
    string    项目空间的id
  rrs.[N].dst_program.name
    string    项目空间名称
  rrs.[N].accept_status
    string    接纳状态: WAITING | ACEPTED | REJECTED
  rrs.[N].node_type
    string    节点类型: RR
  rrs.[N].parent
    string    父RR id
  rrs.[N].fields_map.subject.name
    string    字段名称
  rrs.[N].fields_map.subject.field_id
    string    字段id
  rrs.[N].fields_map.subject.label
    string    字段页面显示
  rrs.[N].fields_map.subject.type
    string    字段值输入的类型
  rrs.[N].fields_map.subject.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.subject.value
    string    字段值
  rrs.[N].fields_map.status.name
    string    字段名称
  rrs.[N].fields_map.status.field_id
    string    字段id
  rrs.[N].fields_map.status.label
    string    字段页面显示
  rrs.[N].fields_map.status.type
    string    字段值输入的类型
  rrs.[N].fields_map.status.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.status.value.id
    string    字段值的id
  rrs.[N].fields_map.status.value.name
    string    字段值
  rrs.[N].fields_map.plan_start_date.name
    string    字段名称
  rrs.[N].fields_map.plan_start_date.field_id
    string    字段id
  rrs.[N].fields_map.plan_start_date.label
    string    字段页面显示
  rrs.[N].fields_map.plan_start_date.type
    string    字段值输入的类型
  rrs.[N].fields_map.plan_start_date.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.plan_start_date.value
    string    字段值
  rrs.[N].fields_map.plan_due_date.name
    string    字段名称
  rrs.[N].fields_map.plan_due_date.field_id
    string    字段id
  rrs.[N].fields_map.plan_due_date.label
    string    字段页面显示
  rrs.[N].fields_map.plan_due_date.type
    string    字段值输入的类型
  rrs.[N].fields_map.plan_due_date.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.plan_due_date.value
    string    字段值
  rrs.[N].fields_map.expected_due_date.name
    string    字段名称
  rrs.[N].fields_map.expected_due_date.field_id
    string    字段id
  rrs.[N].fields_map.expected_due_date.label
    string    字段页面显示
  rrs.[N].fields_map.expected_due_date.type
    string    字段值输入的类型
  rrs.[N].fields_map.expected_due_date.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.expected_due_date.value
    string    字段值
  rrs.[N].fields_map.tag.name
    string    字段名称
  rrs.[N].fields_map.tag.field_id
    string    字段id
  rrs.[N].fields_map.tag.label
    string    字段页面显示
  rrs.[N].fields_map.tag.type
    string    字段值输入的类型
  rrs.[N].fields_map.tag.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.tag.value.[N].tag_id
    string    标签的id
  rrs.[N].fields_map.tag.value.[N].name
    string    标签的内容
  rrs.[N].fields_map.tag.value.[N].color
    integer    标签颜色索引, 0到7
  rrs.[N].fields_map.approver.name
    string    字段名称
  rrs.[N].fields_map.approver.field_id
    string    字段id
  rrs.[N].fields_map.approver.label
    string    字段页面显示
  rrs.[N].fields_map.approver.type
    string    字段值输入的类型
  rrs.[N].fields_map.approver.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.approver.value.user_id
    string    用户uuid
  rrs.[N].fields_map.approver.value.user_name
    string    用户名
  rrs.[N].fields_map.approver.value.nick_name
    string    昵称
  rrs.[N].fields_map.approver.value.domain_id
    string    租户uuid
  rrs.[N].fields_map.approver.value.domain_name
    string    租户名
  rrs.[N].fields_map.assigned_cc.name
    string    字段名称
  rrs.[N].fields_map.assigned_cc.field_id
    string    字段id
  rrs.[N].fields_map.assigned_cc.label
    string    字段页面显示
  rrs.[N].fields_map.assigned_cc.type
    string    字段值输入的类型
  rrs.[N].fields_map.assigned_cc.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.assigned_cc.value.[N].user_id
    string    用户uuid
  rrs.[N].fields_map.assigned_cc.value.[N].user_name
    string    用户名
  rrs.[N].fields_map.assigned_cc.value.[N].nick_name
    string    昵称
  rrs.[N].fields_map.assigned_cc.value.[N].domain_id
    string    租户uuid
  rrs.[N].fields_map.assigned_cc.value.[N].domain_name
    string    租户名
  rrs.[N].fields_map.assigned_to.name
    string    字段名称
  rrs.[N].fields_map.assigned_to.field_id
    string    字段id
  rrs.[N].fields_map.assigned_to.label
    string    字段页面显示
  rrs.[N].fields_map.assigned_to.type
    string    字段值输入的类型
  rrs.[N].fields_map.assigned_to.option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
  rrs.[N].fields_map.assigned_to.value.user_id
    string    用户uuid
  rrs.[N].fields_map.assigned_to.value.user_name
    string    用户名
  rrs.[N].fields_map.assigned_to.value.nick_name
    string    昵称
  rrs.[N].fields_map.assigned_to.value.domain_id
    string    租户uuid
  rrs.[N].fields_map.assigned_to.value.domain_name
    string    租户名
  rrs.[N].fields_map.dst_program.program_id
    string    项目空间的id
  rrs.[N].fields_map.dst_program.name
    string    项目空间名称
  rrs.[N].region
    string    region
  rrs.[N].creator.user_id
    string    用户uuid
  rrs.[N].creator.user_name
    string    用户名
  rrs.[N].creator.nick_name
    string    昵称
  rrs.[N].creator.domain_id
    string    租户uuid
  rrs.[N].creator.domain_name
    string    租户名
  rrs.[N].created_on
    string    创建时间
  rrs.[N].updater.user_id
    string    用户uuid
  rrs.[N].updater.user_name
    string    用户名
  rrs.[N].updater.nick_name
    string    昵称
  rrs.[N].updater.domain_id
    string    租户uuid
  rrs.[N].updater.domain_name
    string    租户名
  rrs.[N].updated_on
    string    最后更新时间
  rrs.[N].sequence
    string    顺序
  rrs.[N].deleted
    boolean    是否已经删除，true 已经删除， false 未删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rrs": [
    {
      "accept_status": "string",
      "created_on": "1626680225895",
      "creator": {
        "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
        "domain_name": "devcloud_test",
        "nick_name": "红海",
        "user_id": "0a938608ac00f2271f2ec01cccb94c19",
        "user_name": "Banna"
      },
      "deleted": false,
      "dst_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "fields_map": {
        "approver": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": {
            "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
            "domain_name": "devcloud_test",
            "nick_name": "红海",
            "user_id": "0a938608ac00f2271f2ec01cccb94c19",
            "user_name": "Banna"
          }
        },
        "assigned_cc": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": [
            {
              "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
              "domain_name": "devcloud_test",
              "nick_name": "红海",
              "user_id": "0a938608ac00f2271f2ec01cccb94c19",
              "user_name": "Banna"
            }
          ]
        },
        "assigned_to": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": {
            "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
            "domain_name": "devcloud_test",
            "nick_name": "红海",
            "user_id": "0a938608ac00f2271f2ec01cccb94c19",
            "user_name": "Banna"
          }
        },
        "dst_program": {
          "name": "样例空间",
          "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
        },
        "expected_due_date": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": "样例"
        },
        "plan_due_date": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": "样例"
        },
        "plan_start_date": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": "样例"
        },
        "status": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": {
            "id": "22",
            "name": "builtin#status_working"
          }
        },
        "subject": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": "样例"
        },
        "tag": {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText",
          "value": [
            "string"
          ]
        }
      },
      "id": "4661233167082606592",
      "node_type": "RR",
      "parent": "4659830057079767040",
      "region": "cn-north-7",
      "sequence": "5864667",
      "src_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "updated_on": "1626680225895",
      "updater": {
        "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
        "domain_name": "devcloud_test",
        "nick_name": "红海",
        "user_id": "0a938608ac00f2271f2ec01cccb94c19",
        "user_name": "Banna"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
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
