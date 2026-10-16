# ShowTaskDefects

根据检查任务ID分页查询缺陷结果详情。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/tasks/{{task_id}}/defects-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务ID
  --limit
    optional    integer    query    每页显示的数量,每页最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量
  --severity
    optional    string    query    严重级别，0致命，1严重，2一般，3提示
  --status_ids
    optional    string    query    问题状态筛选
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck ShowTaskDefects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ShowTaskDefects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "status_ids": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ShowTaskDefects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  defects.[N].defect_id
    string    缺陷的id
  defects.[N].defect_checker_name
    string    缺陷对应检查项的名称
  defects.[N].defect_status
    string    缺陷的状态0为解决 1已解决 2已忽略
  defects.[N].rule_system_tags
    string    规则标签,多个标签用逗号隔开
  defects.[N].rule_name
    string    规则名
  defects.[N].line_number
    string    缺陷所在文件行号
  defects.[N].defect_content
    string    缺陷描述
  defects.[N].defect_level
    string    缺陷等级，0致命，1严重，2一般，3提示
  defects.[N].file_path
    string    缺陷文件路径
  defects.[N].created_at
    string    创建时间
  defects.[N].issue_key
    string    问题唯一标识
  defects.[N].fragment.[N].line_num
    string    行号
  defects.[N].fragment.[N].line_content
    string    该行代码内容
  defects.[N].fragment.[N].start_offset
    integer    缺陷开始列号
  defects.[N].fragment.[N].end_offset
    integer    缺陷结束列号
  defects.[N].events.[N].description
    string    描述
  defects.[N].events.[N].fix_suggestions.[N]
    array<string>    fix suggestions
  defects.[N].events.[N].line
    integer    缺陷所在行
  defects.[N].events.[N].end_line
    integer    缺陷结束行
  defects.[N].events.[N].code_context_start_line
    integer    缺陷开始行
  defects.[N].events.[N].main
    boolean    代码片段
  defects.[N].events.[N].path
    string    file path
  defects.[N].events.[N].tag
    string    标签
  defects.[N].events.[N].main_buggy_code
    string    main buggy code
  defects.[N].events.[N].code_context
    string    code context
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "defects": [
    {
      "created_at": "2020-07-21T02:12:01Z",
      "defect_checker_name": "Disallow fallthrough of `case` statements",
      "defect_content": "Update or refactor this function so that its implementation doesn't duplicate the one on line 60.",
      "defect_id": "5b71a4594bcb4a69a33f576c3564e6cc",
      "defect_level": "1",
      "defect_status": "0",
      "file_path": "code/types/functions.ts",
      "fragment": [
        {
          "end_offset": -1,
          "line_content": "    export function padding(all: number);",
          "line_num": "78",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    export function padding(topAndBottom: number, leftAndRight: number);",
          "line_num": "79",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    export function padding(top: number, right: number, bottom: number, left: number);",
          "line_num": "80",
          "start_offset": -1
        },
        {
          "end_offset": 19,
          "line_content": "    export function padding(a: number, b?: number, c?: number, d?: number) {",
          "line_num": "81",
          "start_offset": 11
        },
        {
          "end_offset": -1,
          "line_content": "        if (b === undefined \u0026\u0026 c === undefined \u0026\u0026 d === undefined) {",
          "line_num": "82",
          "start_offset": -1
        }
      ],
      "issue_key": "AA76E96XXXXXXXXXXXXXXXXXCAAE5",
      "line_number": "81",
      "rule_name": "FossScan.1 OpenSource Software",
      "rule_system_tags": "fossscan"
    },
    {
      "created_at": "2020-07-21T02:12:01Z",
      "defect_checker_name": "Disallow fallthrough of `case` statements",
      "defect_content": "Update or refactor this function so that its implementation doesn't duplicate the one on line 173.",
      "defect_id": "5b71a4594wtrfsgrew546t466c3564e6cc",
      "defect_level": "1",
      "defect_status": "0",
      "file_path": "code/types/types.ts",
      "fragment": [
        {
          "end_offset": -1,
          "line_content": "    var _value;",
          "line_num": "187",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    function getOrSet(): number;",
          "line_num": "188",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    function getOrSet(value: number);",
          "line_num": "189",
          "start_offset": -1
        },
        {
          "endOffset": 12,
          "line_content": " \"    function getOrSet(value?: number) {\"",
          "line_num": "190",
          "startOffset": 4
        },
        {
          "end_offset": -1,
          "line_content": " \"        if (value === undefined) {\"",
          "line_num": "191",
          "start_offset": -1
        }
      ],
      "issue_key": "AA76E96XXXXXXXXXXXXXXXXXFE3B6",
      "line_number": "190",
      "rule_name": "FossScan.1 OpenSource Software",
      "rule_system_tags": "fossscan"
    }
  ],
  "total": 2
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
