# ListTestCaseHistories

查询用例修改历史记录

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/testcases/{{testcase_id}}/histories/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --testcase_id
    required    string    path    用例ID，长度11-34位字符（字母和数字）。
  --limit
    required    integer    body    每页显示的条目数量,最大支持200条
  --offset
    required    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于20000
  --version_id
    required    string    body    版本ID（分支ID或测试计划ID），长度11-34位字符（字母和数字）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestCaseHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestCaseHistories --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 10,
    "offset": 0,
    "version_id": "932opbuaarweqf"
  },
  "path": {
    "project_id": "value",
    "testcase_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestCaseHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  values.[N].author
    string    资源历史记录创建人ID
  values.[N].region
    string    逻辑region
  values.[N].changes.[N].field_name
    string    变更字段
  values.[N].changes.[N].custom_field_type
    string    测试用例自定义字段类型
  values.[N].changes.[N].old_change_info.tracker_name
    string    工作项类型
  values.[N].changes.[N].old_change_info.value
    string    值
  values.[N].changes.[N].old_change_info.key
    string    key
  values.[N].changes.[N].old_change_info.object_value
    object    对象值
  values.[N].changes.[N].old_change_info.object_key
    object    对象key
  values.[N].changes.[N].old_change_info.tracker_names
    object    缺陷类型
  values.[N].changes.[N].old_change_info.board_info.[N]
    array<object>    归属看板信息，用例关联工作项信息使用
  values.[N].changes.[N].new_change_info.tracker_name
    string    工作项类型
  values.[N].changes.[N].new_change_info.value
    string    值
  values.[N].changes.[N].new_change_info.key
    string    key
  values.[N].changes.[N].new_change_info.object_value
    object    对象值
  values.[N].changes.[N].new_change_info.object_key
    object    对象key
  values.[N].changes.[N].new_change_info.tracker_names
    object    缺陷类型
  values.[N].changes.[N].new_change_info.board_info.[N]
    array<object>    归属看板信息，用例关联工作项信息使用
  values.[N].id
    string    历史记录id
  values.[N].testcase_id
    string    用例id
  values.[N].creation_date
    string    创建时间
  values.[N].create_date_timestamp
    integer    创建时间时间戳
  values.[N].author_name
    string    创建人名称
  values.[N].project_id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "values": [
    {
      "author": "10001",
      "author_name": "名称",
      "changes": [
        {
          "custom_field_type": "text",
          "field_name": "name",
          "new_change_info": {
            "board_info": [
              {}
            ],
            "key": "ddddd",
            "object_key": {},
            "object_value": {},
            "tracker_name": "AR",
            "tracker_names": {},
            "value": "aaaaa"
          },
          "old_change_info": {
            "board_info": [
              {}
            ],
            "key": "ddddd",
            "object_key": {},
            "object_value": {},
            "tracker_name": "AR",
            "tracker_names": {},
            "value": "aaaaa"
          }
        }
      ],
      "create_date_timestamp": 1660617231016,
      "creation_date": "2022-11-09 16:37:24",
      "id": "001s90u5o2d1",
      "project_id": "p45e51b060f1b4e82916f9d2c33e8eb28",
      "region": "szv",
      "testcase_id": "001s16gt6q5"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
