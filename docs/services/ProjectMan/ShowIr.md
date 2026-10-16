# ShowIr

查询单个IR

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/irs/{{ir_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ir_id
    required    string    path    IR的id
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
```

## 请求示例

```bash
hcloud ProjectMan ShowIr --cli-profile=profileName --ir_id=value --program_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ir_id
    string    IR的id
  src_program.program_id
    string    项目空间的id
  src_program.name
    string    项目空间名称
  dst_program.program_id
    string    项目空间的id
  dst_program.name
    string    项目空间名称
  accept_status
    string    接纳状态: 待接纳 WAITING 已接纳 ACCEPTED 已拒绝 REJECTED
  node_type
    string    节点类型:  SUB_IR |TBD_IR
  parent
    string    父IR id
  subject
    string    标题
  status
    string    状态 (新建：1,规划中：2,开发中：3,已完成：4, 已拒绝：5)
  tags.[N].tag_id
    string    标签的id
  tags.[N].name
    string    标签的内容
  tags.[N].color
    integer    标签颜色索引, 0到7
  description
    string    描述
  assigned_to.gender
    string    性别
  assigned_to.user_id
    string    用户uuid
  assigned_to.user_name
    string    用户名
  assigned_to.nick_name
    string    昵称
  assigned_to.domain_id
    string    租户uuid
  assigned_to.domain_name
    string    租户名
  plan_start_date
    string    预计开始日期，年-月-日
  plan_due_date
    string    预计结束日期，年-月-日
  priority
    string    优先级，可选(低,中,高)；
  importance
    string    重要程度 可选(提示,一般,重要,关键)；
  assigned_cc.[N].gender
    string    性别
  assigned_cc.[N].user_id
    string    用户uuid
  assigned_cc.[N].user_name
    string    用户名
  assigned_cc.[N].nick_name
    string    昵称
  assigned_cc.[N].domain_id
    string    租户uuid
  assigned_cc.[N].domain_name
    string    租户名
  done_ratio
    string    完成度 可选("0%","20%","40%","60%","80%","100%")
  region
    string    region
  child_count
    integer    直接子节点数量
  creator.gender
    string    性别
  creator.user_id
    string    用户uuid
  creator.user_name
    string    用户名
  creator.nick_name
    string    昵称
  creator.domain_id
    string    租户uuid
  creator.domain_name
    string    租户名
  created_time
    integer    创建时间,长整型时间戳
  updater.gender
    string    性别
  updater.user_id
    string    用户uuid
  updater.user_name
    string    用户名
  updater.nick_name
    string    昵称
  updater.domain_id
    string    租户uuid
  updater.domain_name
    string    租户名
  updated_time
    integer    最后更新时间，长整型时间戳
  sequence
    string    编号
  custom_fields.[N].name
    string    字段名称
  custom_fields.[N].field_id
    string    字段id
  custom_fields.[N].label
    string    字段页面显示
  custom_fields.[N].type
    string    字段值输入的类型
  custom_fields.[N].option_source
    string    字段值的来源范围，User 字段值可以是在项目空间中的所有成员，tag 标签，
    Status 状态，Importance 重要程度，Priority 优先级
    Direct 字段值为根据数据类型type输入值,Text 字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
