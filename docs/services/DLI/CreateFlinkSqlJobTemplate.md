# CreateFlinkSqlJobTemplate

在DLI服务中新建一个Flink作业模板，最多100个。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/job-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    模块名称，长度限制：0-57个字符 。
  --desc
    optional    string    body    模板描述，长度限制：0-2048个字符。
  --job_type
    optional    string    body    作业模板的类型，默认为flink_sql_job，仅支持flink_sql_job和flink_opensource_sql_job
  --sql_body
    optional    string    body    Stream SQL语句，至少包含source，query，sink三个部分, 长度限制：0-2048个字符。
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateFlinkSqlJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateFlinkSqlJobTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desc": "模板描述。",
    "job_type": "flink_sql_job",
    "name": "simple_stream_sql",
    "sql_body": "select * from source_table",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateFlinkSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求是否成功
  message
    string    消息内容
  template.create_time
    integer    模板创建时间。
  template.desc
    string    模板描述。
  template.job_type
    string    作业模板类型。
  template.name
    string    模板名称。
  template.template_id
    integer    模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "新建成功",
  "template": {
    "create_time": 1516952710040,
    "desc": "快速上手示例",
    "job_type": "flink_sql_job",
    "name": "IoT_example",
    "template_id": 0
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.18006",
  "error_msg": "模板名不能为空请指定一个非空的模板名"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
