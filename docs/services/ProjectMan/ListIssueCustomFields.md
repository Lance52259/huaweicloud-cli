# ListIssueCustomFields

查询Scrum工作项自定义字段的可选列表,符合custom_fields或者names条件的都返回,2个值都不传，返回所有的自定义字段列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/issues/custom-fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --custom_fields.[N]
    optional    array<string>    body    自定义字段
  --included_not_in_use
    optional    boolean    body    查询结果是否包括未使用的自定义字段，默认仅查询使用中的自定义字段，设为true时查询项目中所有自定义字段
  --names.[N]
    optional    array<string>    body    自定义字段页面显示的含义
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIssueCustomFields --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIssueCustomFields --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_fields": [
      {}
    ],
    "included_not_in_use": true,
    "names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan ListIssueCustomFields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datas.[N].name
    string    自定义字段
  datas.[N].custom_field
    string    自定义字段
  datas.[N].options
    string    自定义字段的可选值，多个值以英文逗号区分
  datas.[N].type
    string    自定义字段类型，
    textArea 多行文本，只能包含汉字、英文大小写字母、数字、下划线和连接符，不能超过500字符；
    text 单行文本， 只能包含汉字、英文大小写字母、数字、下划线和连接符，不能超过500字符；
    select 下拉框，只能包含汉字、英文大小写字母、数字、下划线和连接符，每个选项最大长度40个字符，最多可定义60个选项；
    number 数字，取值范围由用户创建自定义字段时设置；
    date 日期 精确到年月日， time_date 日期 精确到时分秒， 长整型时间戳；
    checkbox 多选框，只能包含汉字、英文大小写字母、数字、下划线和连接符，每个选项最大长度40个字符，最多可定义60个选项；
    radio 单选框，只能包含汉字、英文大小写字母、数字、下划线和连接符，每个选项最大长度40个字符，最多可定义60个选项；
  datas.[N].tracker_ids.[N]
    array<integer>    自定义字段支持的工作项类型 2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  datas.[N].create_time
    string    自定义字段创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"datas\": [\n    {\n      \"name\": \"selectName\",\n      \"custom_field\": \"custom_field16\",\n      \"options\": \"selectName1,selectName2\",\n      \"type\": \"ratio\",\n      \"tracker_ids\": [\n        7\n      ],\n      \"create_time\": \"2023-05-17T09:50:04+08:00\"\n    }\n  ]\n}"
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
