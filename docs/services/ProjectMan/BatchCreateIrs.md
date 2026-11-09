# BatchCreateIrs

用于批量创建同一类型IR（比如批量创建父IR，或同一父IR下的子IR，不允许同时创建父IR与子IR）；批量创建父IR时，所有传入实体的node_type必须为TBD_IR；批量创建子IR时，所有传入实体的node_type必须为SUB_IR；所有传入实体的src_program（提出项目空间id）必须与请求url中的program_id一致；所有dst_program（归属项目空间id）必须相同，且IR的处理人必须在归属项目空间中；返回结果全部成功或者一个失败就全部失败；创建TBD_IR时，parent为无效参数

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/programs/{{program_id}}/irs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id（提出空间），32位的uuid
  --irs.[N].assigned_to
    required    string    body    处理人，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必选
  --irs.[N].dst_program
    required    string    body    归属项目空间id，32位uuid对应的program_id
  --irs.[N].node_type
    required    string    body    节点类型，TBD_IR表示父IR，SUB_IR表示子IR
  --irs.[N].src_program
    required    string    body    提出项目空间id，32位uuid对应的program_id
  --irs.[N].subject
    required    string    body    标题
  --irs.[N].assigned_cc.[N]
    optional    array<string>    body    抄送人，用户id
  --irs.[N].description
    optional    string    body    描述
  --irs.[N].done_ratio
    optional    string    body    完成度 可选("0%","20%","40%","60%","80%","100%")，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必填
  --irs.[N].fields.[N].field_id
    optional    string    body    字段id, 自定义字段必填
  --irs.[N].fields.[N].name
    optional    string    body    字段名称
  --irs.[N].fields.[N].value.[N]
    optional    array<string>    body    字段值
  --irs.[N].importance
    optional    string    body    重要程度 可选(提示,一般,重要,关键)，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必填；
  --irs.[N].parent
    optional    string    body    当创建子IR时有效，指定父IR的id
  --irs.[N].plan_due_date
    optional    string    body    预计结束日期，年-月-日，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必填
  --irs.[N].plan_start_date
    optional    string    body    预计开始日期，年-月-日，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必填
  --irs.[N].priority
    optional    string    body    优先级，可选(低,中,高)，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必填；
  --irs.[N].tags.[N]
    optional    array<string>    body    标签id，租户设置->项目管理->IR字段配置中设置为必填，则该字段为必选
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan BatchCreateIrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchCreateIrs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "irs": [
      {
        "assigned_cc": [
          {}
        ],
        "assigned_to": "b1d239f743724e228fde11fe58b228d7",
        "description": "创建IR样例",
        "done_ratio": "0%",
        "dst_program": "41b5ccfa79904a9b9780005cd5ecc4d4",
        "fields": [
          {
            "field_id": "1",
            "name": "subject",
            "value": [
              {}
            ]
          }
        ],
        "importance": "一般",
        "node_type": "TBD_IR",
        "parent": "string",
        "plan_due_date": "2021-7-18",
        "plan_start_date": "2021-7-8",
        "priority": "低",
        "src_program": "41b5ccfa79904a9b9780005cd5ecc4d4",
        "subject": "创建IR样例",
        "tags": [
          {}
        ]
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
hcloud ProjectMan BatchCreateIrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  irs.[N].ir_id
    string    IR的id
  irs.[N].src_program.program_id
    string    项目空间的id
  irs.[N].src_program.name
    string    项目空间名称
  irs.[N].dst_program.program_id
    string    项目空间的id
  irs.[N].dst_program.name
    string    项目空间名称
  irs.[N].accept_status
    string    接纳状态: 待接纳 WAITING 已接纳 ACCEPTED 已拒绝 REJECTED
  irs.[N].node_type
    string    节点类型:  SUB_IR |TBD_IR
  irs.[N].parent
    string    父IR id
  irs.[N].subject
    string    标题
  irs.[N].status
    string    状态 (新建：1,规划中：2,开发中：3,已完成：4, 已拒绝：5)
  irs.[N].tags.[N].tag_id
    string    标签的id
  irs.[N].tags.[N].name
    string    标签的内容
  irs.[N].tags.[N].color
    integer    标签颜色索引, 0到7
  irs.[N].description
    string    描述
  irs.[N].assigned_to.gender
    string    性别
  irs.[N].assigned_to.user_id
    string    用户uuid
  irs.[N].assigned_to.user_name
    string    用户名
  irs.[N].assigned_to.nick_name
    string    昵称
  irs.[N].assigned_to.domain_id
    string    租户uuid
  irs.[N].assigned_to.domain_name
    string    租户名
  irs.[N].plan_start_date
    string    预计开始日期，年-月-日
  irs.[N].plan_due_date
    string    预计结束日期，年-月-日
  irs.[N].priority
    string    优先级，可选(低,中,高)；
  irs.[N].importance
    string    重要程度 可选(提示,一般,重要,关键)；
  irs.[N].assigned_cc.[N].gender
    string    性别
  irs.[N].assigned_cc.[N].user_id
    string    用户uuid
  irs.[N].assigned_cc.[N].user_name
    string    用户名
  irs.[N].assigned_cc.[N].nick_name
    string    昵称
  irs.[N].assigned_cc.[N].domain_id
    string    租户uuid
  irs.[N].assigned_cc.[N].domain_name
    string    租户名
  irs.[N].done_ratio
    string    完成度 可选("0%","20%","40%","60%","80%","100%")
  irs.[N].region
    string    region
  irs.[N].child_count
    integer    直接子节点数量
  irs.[N].creator.gender
    string    性别
  irs.[N].creator.user_id
    string    用户uuid
  irs.[N].creator.user_name
    string    用户名
  irs.[N].creator.nick_name
    string    昵称
  irs.[N].creator.domain_id
    string    租户uuid
  irs.[N].creator.domain_name
    string    租户名
  irs.[N].created_time
    integer    创建时间,长整型时间戳
  irs.[N].updater.gender
    string    性别
  irs.[N].updater.user_id
    string    用户uuid
  irs.[N].updater.user_name
    string    用户名
  irs.[N].updater.nick_name
    string    昵称
  irs.[N].updater.domain_id
    string    租户uuid
  irs.[N].updater.domain_name
    string    租户名
  irs.[N].updated_time
    integer    最后更新时间，长整型时间戳
  irs.[N].sequence
    string    编号
  irs.[N].custom_fields.[N].name
    string    字段名称
  irs.[N].custom_fields.[N].field_id
    string    字段id
  irs.[N].custom_fields.[N].label
    string    字段页面显示
  irs.[N].custom_fields.[N].type
    string    字段值输入的类型
  irs.[N].custom_fields.[N].option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "irs": [
    {
      "accept_status": "待接纳",
      "assigned_cc": [
        "string"
      ],
      "assigned_to": "string",
      "child_count": 0,
      "created_time": 1623123226808,
      "creator": "string",
      "custom_fields": [
        {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText"
        }
      ],
      "description": "创建IR样例",
      "done_ratio": "0%",
      "dst_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "importance": "一般",
      "ir_id": "4647241055560245248",
      "node_type": "TBD_IR",
      "parent": "4647409374213619712",
      "plan_due_date": "2021-07-18",
      "plan_start_date": "2021-07-08",
      "priority": "低",
      "region": "cn-north-7",
      "sequence": "7292456",
      "src_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "status": "新建",
      "subject": "创建IR样例",
      "tags": [
        "string"
      ],
      "updated_time": 1623404966015,
      "updater": "string"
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
